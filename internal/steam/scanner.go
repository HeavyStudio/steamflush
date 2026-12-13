package steam

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Scanner encapsulates the operations for tracking and cleaning orphan files
type Scanner struct {
	info *Info
}

// NewScanner creates a new scanner service instance using the resolved paths
func NewScanner(info *Info) *Scanner {
	return &Scanner{info: info}
}

// FindOrphans browses the shadercache folder of every library to spot abandoned directories
func (s *Scanner) FindOrphans(ctx context.Context) ([]AppInfo, error) {
	libs, unreachable, err := s.libraries()
	if err != nil {
		return nil, err
	}

	var orphans []string
	seen := make(map[string]bool)
	for _, lib := range libs {
		files, err := os.ReadDir(lib.shaderCacheDir)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read shadercache directory: %w", err)
		}

		for _, file := range files {
			appID := file.Name()
			if !file.IsDir() || seen[appID] || strings.Trim(appID, "0123456789") != "" {
				continue
			}
			seen[appID] = true

			installed, err := isInstalled(appID, libs, unreachable)
			if err != nil {
				fmt.Printf("Warning: failed to check manifest for app %s: %v\n", appID, err)
				continue
			}
			if !installed {
				orphans = append(orphans, appID)
			}
		}
	}

	names, err := GetAppNamesBatch(ctx, orphans)
	if err != nil {
		fmt.Printf("Warning: failed to fetch game names: %v\n", err)
	}

	var results []AppInfo
	for _, appID := range orphans {
		name, resolved := names[appID]
		if resolved && name == "" {
			continue
		}
		if !resolved {
			name = "Unknown Game (" + appID + ")"
		}

		size := s.cacheSize(appID, libs)

		results = append(results, AppInfo{
			AppID: appID,
			Name:  name,
			Size:  size,
		})
	}

	return results, nil
}

func isInstalled(appID string, libs []library, unreachable map[string]bool) (bool, error) {
	if unreachable[appID] {
		return true, nil
	}
	for _, lib := range libs {
		_, err := os.Stat(filepath.Join(lib.appsDir, "appmanifest_"+appID+".acf"))
		if err == nil {
			return true, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return false, err
		}
	}
	return false, nil
}

// cacheSize adds up the app's shader cache across libraries, counting a folder
// reachable through two paths only once.
func (s *Scanner) cacheSize(appID string, libs []library) int64 {
	var size int64
	var seen []os.FileInfo
	for _, lib := range libs {
		path := filepath.Join(lib.shaderCacheDir, appID)
		info, err := os.Lstat(path)
		if err != nil || slices.ContainsFunc(seen, func(other os.FileInfo) bool { return os.SameFile(info, other) }) {
			continue
		}
		seen = append(seen, info)
		size += s.GetDirectorySize(path)
	}
	return size
}

// GetOrphanInfo resolves the display metadata (name + size) for a single
// shadercache entry without scanning the whole directory. The size is read
// before any deletion; the name is resolved cache-first, so in the normal
// flow (the name was already cached during the scan) this triggers no network
// request. Falls back to a placeholder name if resolution fails.
func (s *Scanner) GetOrphanInfo(ctx context.Context, appID string) (AppInfo, error) {
	if appID == "" || strings.Trim(appID, "0123456789") != "" {
		return AppInfo{}, fmt.Errorf("invalid appID")
	}

	libs, _, err := s.libraries()
	if err != nil {
		return AppInfo{}, err
	}
	size := s.cacheSize(appID, libs)

	names, err := GetAppNamesBatch(ctx, []string{appID})
	if err != nil {
		// Non-fatal: keep the size and fall back to a placeholder name.
		fmt.Printf("Warning: failed to fetch name for app %s: %v\n", appID, err)
	}

	name := names[appID]
	if name == "" {
		name = "Unknown Game (" + appID + ")"
	}

	return AppInfo{AppID: appID, Name: name, Size: size}, nil
}

// GetDirectorySize calculates the total size of a directory by walking its files
func (s *Scanner) GetDirectorySize(path string) int64 {
	var size int64
	err := filepath.WalkDir(path, func(currentPath string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() {
			info, err := d.Info()
			if err == nil {
				size += info.Size()
			}
		}

		return nil
	})

	if err != nil {
		fmt.Printf("Warning: failed to fully calculate size for %s: %v\n", path, err)
	}

	return size
}

// RemoveShaderCache safely deletes the shadercache folders of a specific AppID in every library
func (s *Scanner) RemoveShaderCache(appID string) error {
	if appID == "" || strings.Trim(appID, "0123456789") != "" {
		return fmt.Errorf("invalid appID")
	}

	libs, _, err := s.libraries()
	if err != nil {
		return err
	}

	for _, lib := range libs {
		cleaned := filepath.Join(lib.shaderCacheDir, appID)
		if !strings.HasPrefix(cleaned, filepath.Clean(lib.shaderCacheDir)+string(filepath.Separator)) {
			return fmt.Errorf("security violation: path traversal detected")
		}
		if err := os.RemoveAll(cleaned); err != nil {
			return fmt.Errorf("failed to delete shadercache for %s: %w", appID, err)
		}
	}
	return nil
}

// RemoveShaderCacheBatch iterates through a list of AppIDs and attempts to remove their shadercache folders
func (s *Scanner) RemoveShaderCacheBatch(ctx context.Context, appIDs []string) []string {
	names, err := GetAppNamesBatch(ctx, appIDs)
	if err != nil {
		fmt.Printf("Warning: failed to fetch game names for history: %v\n", err)
		names = make(map[string]string)
	}

	var failedIDs []string
	var historyItems []CleanedItem
	var totalBytesFreed int64

	libs, _, err := s.libraries()
	if err != nil {
		fmt.Printf("Warning: failed to list Steam libraries: %v\n", err)
		return appIDs
	}

	for _, id := range appIDs {
		size := s.cacheSize(id, libs)

		name := names[id]
		if name == "" {
			name = "Unknown Game (" + id + ")"
		}

		if err := s.RemoveShaderCache(id); err != nil {
			failedIDs = append(failedIDs, id)
		} else {
			totalBytesFreed += size
			historyItems = append(historyItems, CleanedItem{
				AppID: id,
				Name:  name,
				Size:  size,
			})
		}
	}

	if len(historyItems) > 0 {
		if err := AddCleanRecord(len(historyItems), totalBytesFreed, historyItems); err != nil {
			fmt.Printf("Warning: failed to save cleaning history: %v\n", err)
		}
	}

	return failedIDs
}

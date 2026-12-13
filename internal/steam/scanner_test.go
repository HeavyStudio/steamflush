package steam

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestRemoveShaderCacheRejectsInvalidAppID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		appID string
	}{
		{"empty", ""},
		{"current directory", "."},
		{"parent directory", ".."},
		{"relative traversal", "../compatdata"},
		{"nested traversal", "730/../.."},
		{"absolute path", "/etc"},
		{"letters", "12a"},
		{"trailing space", "730 "},
		{"negative number", "-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			info := newLibrary(t)
			kept := []string{
				filepath.Join(info.ShaderCacheDir, "730", "cache.bin"),
				filepath.Join(info.AppsDir, "compatdata", "pfx"),
			}
			for _, path := range kept {
				writeFile(t, path, "data")
			}

			if err := NewScanner(info).RemoveShaderCache(tt.appID); err == nil {
				t.Errorf("RemoveShaderCache(%q) = nil, want an error", tt.appID)
			}

			for _, path := range kept {
				if !exists(t, path) {
					t.Errorf("%s was deleted", path)
				}
			}
		})
	}
}

func TestRemoveShaderCacheDeletesOnlyTheTarget(t *testing.T) {
	t.Parallel()
	info := newLibrary(t)
	target := filepath.Join(info.ShaderCacheDir, "730")
	neighbour := filepath.Join(info.ShaderCacheDir, "7300", "cache.bin")
	writeFile(t, filepath.Join(target, "nested", "cache.bin"), "data")
	writeFile(t, neighbour, "data")

	if err := NewScanner(info).RemoveShaderCache("730"); err != nil {
		t.Fatal(err)
	}

	if exists(t, target) {
		t.Errorf("%s still exists", target)
	}
	if !exists(t, neighbour) {
		t.Errorf("%s was deleted", neighbour)
	}
}

func TestRemoveShaderCacheDoesNotFollowSymlinks(t *testing.T) {
	t.Parallel()
	info := newLibrary(t)
	outside := filepath.Join(t.TempDir(), "keep.txt")
	writeFile(t, outside, "data")
	link := filepath.Join(info.ShaderCacheDir, "730")
	if err := os.Symlink(filepath.Dir(outside), link); err != nil {
		t.Fatal(err)
	}

	if err := NewScanner(info).RemoveShaderCache("730"); err != nil {
		t.Fatal(err)
	}

	if exists(t, link) {
		t.Errorf("%s still exists", link)
	}
	if !exists(t, outside) {
		t.Errorf("%s was deleted through the symlink", outside)
	}
}

func TestFindOrphans(t *testing.T) {
	isolateUserDirs(t)
	saveCache(map[string]string{"10": "Installed", "20": "Orphan", "30": ""})
	info := newLibrary(t)
	for _, dir := range []string{"10", "20", "30", "50", "not-an-app"} {
		writeFile(t, filepath.Join(info.ShaderCacheDir, dir, "a.bin"), "1234")
	}
	writeFile(t, filepath.Join(info.ShaderCacheDir, "20", "nested", "b.bin"), "123456")
	writeFile(t, filepath.Join(info.ShaderCacheDir, "40"), "a file, not a directory")
	writeFile(t, filepath.Join(info.AppsDir, "appmanifest_10.acf"), "")

	got, err := NewScanner(info).FindOrphans(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	want := []AppInfo{
		{AppID: "20", Name: "Orphan", Size: 10},
		{AppID: "50", Name: "Unknown Game (50)", Size: 4},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FindOrphans() = %+v, want %+v", got, want)
	}
}

func TestFindOrphansWithoutShaderCacheDirectory(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "shadercache")

	got, err := NewScanner(&Info{ShaderCacheDir: path}).FindOrphans(t.Context())

	if err != nil || len(got) != 0 {
		t.Errorf("FindOrphans() = %+v, %v, want no orphans and no error", got, err)
	}
}

func TestFindOrphansWhenShaderCacheIsNotADirectory(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "shadercache")
	writeFile(t, path, "")

	if _, err := NewScanner(&Info{ShaderCacheDir: path}).FindOrphans(t.Context()); err == nil {
		t.Error("FindOrphans() = nil error, want an error")
	}
}

func TestRemoveShaderCacheBatch(t *testing.T) {
	isolateUserDirs(t)
	saveCache(map[string]string{"10": "First", "20": "", "bad": ""})
	info := newLibrary(t)
	writeFile(t, filepath.Join(info.ShaderCacheDir, "10", "a.bin"), "1234")
	writeFile(t, filepath.Join(info.ShaderCacheDir, "20", "a.bin"), "123456")

	failed := NewScanner(info).RemoveShaderCacheBatch(t.Context(), []string{"10", "bad", "20"})

	if want := []string{"bad"}; !reflect.DeepEqual(failed, want) {
		t.Errorf("failed IDs = %v, want %v", failed, want)
	}
	records, err := LoadHistory()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("got %d history records, want 1", len(records))
	}
	want := []CleanedItem{
		{AppID: "10", Name: "First", Size: 4},
		{AppID: "20", Name: "Unknown Game (20)", Size: 6},
	}
	if got := records[0]; got.ItemsCount != 2 || got.BytesFreed != 10 || !reflect.DeepEqual(got.Items, want) {
		t.Errorf("record = %+v, want 2 items, 10 bytes, %+v", got, want)
	}
}

package steam

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type library struct {
	appsDir        string
	shaderCacheDir string
}

// libraries returns the reachable Steam libraries, main one first, and the apps
// Steam lists in libraries that cannot be read, such as a removed SD card.
func (s *Scanner) libraries() ([]library, map[string]bool, error) {
	libs := []library{{appsDir: s.info.AppsDir, shaderCacheDir: s.info.ShaderCacheDir}}
	unreachable := make(map[string]bool)

	data, err := os.ReadFile(filepath.Join(s.info.AppsDir, "libraryfolders.vdf"))
	if errors.Is(err, os.ErrNotExist) {
		return libs, unreachable, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("read library list: %w", err)
	}

	document, err := parseVDF(string(data))
	if err != nil {
		return nil, nil, fmt.Errorf("parse library list: %w", err)
	}
	folders, ok := document["libraryfolders"].(map[string]any)
	if !ok {
		return nil, nil, errors.New("parse library list: no libraryfolders section")
	}

	var seen []os.FileInfo
	if main, err := os.Stat(s.info.AppsDir); err == nil {
		seen = append(seen, main)
	}

	for _, key := range slices.Sorted(maps.Keys(folders)) {
		folder, ok := folders[key].(map[string]any)
		if !ok {
			continue
		}
		path, ok := folder["path"].(string)
		if !ok || !filepath.IsAbs(path) {
			continue
		}

		appsDir := filepath.Join(path, "steamapps")
		info, err := os.Stat(appsDir) //nolint:gosec // libraries can be anywhere: the path comes from Steam's own list
		if err != nil {
			apps, _ := folder["apps"].(map[string]any)
			for appID := range apps {
				unreachable[appID] = true
			}
			continue
		}
		if slices.ContainsFunc(seen, func(other os.FileInfo) bool { return os.SameFile(info, other) }) {
			continue
		}
		seen = append(seen, info)
		libs = append(libs, library{appsDir: appsDir, shaderCacheDir: filepath.Join(appsDir, "shadercache")})
	}

	return libs, unreachable, nil
}

// parseVDF reads the quoted form of Valve's KeyValues format. Values are either
// strings or nested maps.
func parseVDF(data string) (map[string]any, error) {
	object, _, err := parseVDFObject(data, false)
	return object, err
}

func parseVDFObject(data string, nested bool) (map[string]any, string, error) {
	object := make(map[string]any)
	for {
		key, quoted, rest, err := nextVDFToken(data)
		switch {
		case errors.Is(err, io.EOF) && !nested:
			return object, "", nil
		case err != nil:
			return nil, "", err
		case !quoted && key == "}" && nested:
			return object, rest, nil
		case !quoted:
			return nil, "", fmt.Errorf("unexpected %q", key)
		}

		value, quoted, rest, err := nextVDFToken(rest)
		switch {
		case err != nil:
			return nil, "", err
		case quoted:
			object[key] = value
		case value == "{":
			object[key], rest, err = parseVDFObject(rest, true)
			if err != nil {
				return nil, "", err
			}
		default:
			return nil, "", fmt.Errorf("unexpected %q", value)
		}
		data = rest
	}
}

func nextVDFToken(data string) (token string, quoted bool, rest string, err error) {
	data = strings.TrimLeft(data, " \t\r\n")
	switch {
	case data == "":
		return "", false, "", io.EOF
	case data[0] == '{' || data[0] == '}':
		return data[:1], false, data[1:], nil
	case data[0] != '"':
		return "", false, "", fmt.Errorf("unexpected character %q", data[0])
	}

	var b strings.Builder
	for i := 1; i < len(data); i++ {
		switch data[i] {
		case '"':
			return b.String(), true, data[i+1:], nil
		case '\\':
			if i+1 < len(data) {
				i++
			}
		}
		b.WriteByte(data[i])
	}
	return "", false, "", io.ErrUnexpectedEOF
}

package steam

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

type offline struct{}

func (offline) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("network access is disabled in tests")
}

func TestMain(m *testing.M) {
	httpClient.Transport = offline{}
	os.Exit(m.Run())
}

func isolateUserDirs(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	return home
}

func newLibrary(t *testing.T) *Info {
	t.Helper()
	apps := filepath.Join(t.TempDir(), "steamapps")
	info := &Info{AppsDir: apps, ShaderCacheDir: filepath.Join(apps, "shadercache")}
	mkdir(t, info.ShaderCacheDir)
	return info
}

func mkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	mkdir(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func exists(t *testing.T, path string) bool {
	t.Helper()
	_, err := os.Lstat(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return err == nil
}

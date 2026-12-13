package steam

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestResolvePaths(t *testing.T) {
	const (
		debian  = ".steam/debian-installation"
		valve   = ".local/share/Steam"
		legacy  = ".steam/steam"
		flatpak = ".var/app/com.valvesoftware.Steam/.local/share/Steam"
	)

	tests := []struct {
		name      string
		installed []string
		want      string
		wantErr   error
	}{
		{name: "debian package", installed: []string{debian}, want: debian},
		{name: "valve layout", installed: []string{valve}, want: valve},
		{name: "legacy layout", installed: []string{legacy}, want: legacy},
		{name: "flatpak", installed: []string{flatpak}, want: flatpak},
		{name: "first match wins", installed: []string{flatpak, valve}, want: valve},
		{name: "not installed", wantErr: ErrSteamNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := isolateUserDirs(t)
			for _, dir := range tt.installed {
				mkdir(t, filepath.Join(home, dir))
			}

			info, err := ResolvePaths()

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ResolvePaths() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			apps := filepath.Join(home, tt.want, "steamapps")
			want := Info{
				AppsDir:        apps,
				ShaderCacheDir: filepath.Join(apps, "shadercache"),
				CompatDataDir:  filepath.Join(apps, "compatdata"),
			}
			if *info != want {
				t.Errorf("ResolvePaths() = %+v, want %+v", *info, want)
			}
		})
	}
}

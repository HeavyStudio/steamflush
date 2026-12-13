package steam

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type listedLibrary struct {
	root string
	apps []string
}

func writeLibraryFolders(t *testing.T, main *Info, libs ...listedLibrary) {
	t.Helper()
	var b strings.Builder
	b.WriteString("\"libraryfolders\"\n{\n")
	for i, lib := range libs {
		fmt.Fprintf(&b, "\t\"%d\"\n\t{\n\t\t\"path\"\t\t%q\n\t\t\"label\"\t\t\"\"\n\t\t\"apps\"\n\t\t{\n", i, lib.root)
		for _, id := range lib.apps {
			fmt.Fprintf(&b, "\t\t\t%q\t\t\"123\"\n", id)
		}
		b.WriteString("\t\t}\n\t}\n")
	}
	b.WriteString("}\n")
	writeFile(t, filepath.Join(main.AppsDir, "libraryfolders.vdf"), b.String())
}

func root(info *Info) string {
	return filepath.Dir(info.AppsDir)
}

func TestFindOrphansAcrossLibraries(t *testing.T) {
	isolateUserDirs(t)
	saveCache(map[string]string{"10": "On SD", "20": "In both caches", "30": "Only on SD", "40": "Unplugged"})
	main, sd := newLibrary(t), newLibrary(t)
	unplugged := filepath.Join(t.TempDir(), "unplugged")
	writeLibraryFolders(t, main,
		listedLibrary{root: root(main)},
		listedLibrary{root: root(sd), apps: []string{"30"}},
		listedLibrary{root: unplugged, apps: []string{"40"}},
	)
	writeFile(t, filepath.Join(sd.AppsDir, "appmanifest_10.acf"), "")
	for _, path := range []string{
		filepath.Join(main.ShaderCacheDir, "10", "a"),
		filepath.Join(main.ShaderCacheDir, "20", "a"),
		filepath.Join(sd.ShaderCacheDir, "20", "a"),
		filepath.Join(sd.ShaderCacheDir, "30", "a"),
		filepath.Join(main.ShaderCacheDir, "40", "a"),
	} {
		writeFile(t, path, "1234")
	}

	got, err := NewScanner(main).FindOrphans(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	want := []AppInfo{
		{AppID: "20", Name: "In both caches", Size: 8},
		{AppID: "30", Name: "Only on SD", Size: 4},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FindOrphans() = %+v, want %+v", got, want)
	}
}

func TestFindOrphansCountsAnAliasedLibraryOnce(t *testing.T) {
	isolateUserDirs(t)
	saveCache(map[string]string{"20": "Orphan"})
	main := newLibrary(t)
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(root(main), alias); err != nil {
		t.Fatal(err)
	}
	writeLibraryFolders(t, main, listedLibrary{root: alias})
	writeFile(t, filepath.Join(main.ShaderCacheDir, "20", "a"), "1234")

	got, err := NewScanner(main).FindOrphans(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	want := []AppInfo{{AppID: "20", Name: "Orphan", Size: 4}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FindOrphans() = %+v, want %+v", got, want)
	}
}

func TestRemoveShaderCacheCleansEveryLibrary(t *testing.T) {
	t.Parallel()
	main, sd := newLibrary(t), newLibrary(t)
	writeLibraryFolders(t, main, listedLibrary{root: root(sd)})
	targets := []string{
		filepath.Join(main.ShaderCacheDir, "20"),
		filepath.Join(sd.ShaderCacheDir, "20"),
	}
	for _, target := range targets {
		writeFile(t, filepath.Join(target, "a"), "1234")
	}

	if err := NewScanner(main).RemoveShaderCache("20"); err != nil {
		t.Fatal(err)
	}

	for _, target := range targets {
		if exists(t, target) {
			t.Errorf("%s still exists", target)
		}
	}
}

func TestUnreadableLibraryListStopsEverything(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		content string
	}{
		{"truncated", "\"libraryfolders\"\n{\n\t\"0\"\n\t{\n\t\t\"path\"\t\t\"/som"},
		{"unbalanced", "\"libraryfolders\"\n{\n"},
		{"unexpected content", "not a vdf file"},
		{"other document", "\"something\"\n{\n}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			info := newLibrary(t)
			writeFile(t, filepath.Join(info.AppsDir, "libraryfolders.vdf"), tt.content)
			cache := filepath.Join(info.ShaderCacheDir, "20", "a")
			writeFile(t, cache, "1234")
			scanner := NewScanner(info)

			if _, err := scanner.FindOrphans(t.Context()); err == nil {
				t.Error("FindOrphans() = nil error, want an error")
			}
			if err := scanner.RemoveShaderCache("20"); err == nil {
				t.Error("RemoveShaderCache() = nil, want an error")
			}
			if !exists(t, cache) {
				t.Errorf("%s was deleted", cache)
			}
		})
	}
}

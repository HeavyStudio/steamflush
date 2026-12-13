package steam

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadHistoryWithoutFile(t *testing.T) {
	isolateUserDirs(t)

	records, err := LoadHistory()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 0 {
		t.Errorf("got %d records, want none", len(records))
	}
}

func TestAddCleanRecordPutsNewestFirst(t *testing.T) {
	isolateUserDirs(t)

	for _, size := range []int64{1, 2} {
		if err := AddCleanRecord(1, size, []CleanedItem{{AppID: "10", Size: size}}); err != nil {
			t.Fatal(err)
		}
	}

	records, err := LoadHistory()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 || records[0].BytesFreed != 2 || records[1].BytesFreed != 1 {
		t.Errorf("records = %+v, want sizes 2 then 1", records)
	}
}

func TestLoadHistoryRejectsCorruptFile(t *testing.T) {
	isolateUserDirs(t)
	writeFile(t, getHistoryFilePath(), "{not json")

	if _, err := LoadHistory(); err == nil {
		t.Error("LoadHistory() = nil error, want an error")
	}
}

func TestAddCleanRecordBacksUpCorruptFile(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{"not json", "{not json"},
		{"truncated", `{"records": [`},
		{"empty", ""},
		{"wrong type", `{"records": "none"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateUserDirs(t)
			path := getHistoryFilePath()
			writeFile(t, path, tt.content)

			if err := AddCleanRecord(1, 5, nil); err != nil {
				t.Fatal(err)
			}

			records, err := LoadHistory()
			if err != nil {
				t.Fatal(err)
			}
			if len(records) != 1 || records[0].BytesFreed != 5 {
				t.Errorf("records = %+v, want the new one only", records)
			}
			backups, err := filepath.Glob(path + ".*.bak")
			if err != nil {
				t.Fatal(err)
			}
			if len(backups) != 1 {
				t.Fatalf("backups = %v, want one", backups)
			}
			data, err := os.ReadFile(backups[0])
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != tt.content {
				t.Errorf("backup = %q, want %q", data, tt.content)
			}
		})
	}
}

func TestAddCleanRecordKeepsUnreadableHistory(t *testing.T) {
	isolateUserDirs(t)
	path := getHistoryFilePath()
	mkdir(t, path)

	if err := AddCleanRecord(1, 5, nil); err == nil {
		t.Error("AddCleanRecord() = nil, want an error")
	}

	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		t.Errorf("%s was replaced", path)
	}
}

func TestAddCleanRecordLeavesNoTemporaryFile(t *testing.T) {
	isolateUserDirs(t)

	if err := AddCleanRecord(1, 5, nil); err != nil {
		t.Fatal(err)
	}

	path := getHistoryFilePath()
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != filepath.Base(path) {
		t.Errorf("entries = %v, want only %s", entries, filepath.Base(path))
	}
}

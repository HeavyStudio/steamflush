package steam

import "testing"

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

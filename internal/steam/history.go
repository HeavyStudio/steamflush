package steam

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type CleanedItem struct {
	AppID string `json:"app_id"`
	Name  string `json:"name"`
	Size  int64  `json:"size"`
}

type CleanRecord struct {
	Timestamp  string        `json:"timestamp"`
	ItemsCount int           `json:"items_count"`
	BytesFreed int64         `json:"bytes_freed"`
	Items      []CleanedItem `json:"items"`
}

type HistoryStore struct {
	Records []CleanRecord `json:"records"`
}

// Get the history file
func getHistoryFilePath() string {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = "."
	}
	appDir := filepath.Join(configDir, "steamflush")
	return filepath.Join(appDir, "history.json")
}

// Load history from disk
func LoadHistory() ([]CleanRecord, error) {
	filepath := getHistoryFilePath()
	data, err := os.ReadFile(filepath) //nolint:gosec // path built from the user's config directory
	if err != nil {
		if os.IsNotExist(err) {
			return []CleanRecord{}, nil
		}
		return nil, err
	}

	var store HistoryStore
	if err := json.Unmarshal(data, &store); err != nil {
		return nil, err
	}

	return store.Records, nil
}

// AddCleanRecord saves a new cleaning session. A history that cannot be parsed
// is set aside as a backup instead of being overwritten.
func AddCleanRecord(itemsCount int, bytesFreed int64, items []CleanedItem) error {
	records, err := LoadHistory()
	if err != nil {
		if !isCorrupt(err) {
			return fmt.Errorf("load history: %w", err)
		}
		if err := backUpHistory(); err != nil {
			return fmt.Errorf("back up corrupt history: %w", err)
		}
	}

	newRecord := CleanRecord{
		Timestamp:  time.Now().Format(time.RFC3339),
		ItemsCount: itemsCount,
		BytesFreed: bytesFreed,
		Items:      items,
	}

	records = append([]CleanRecord{newRecord}, records...)

	store := HistoryStore{Records: records}
	data, err := json.MarshalIndent(store, "", " ")
	if err != nil {
		return err
	}

	path := getHistoryFilePath()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("create history directory: %w", err)
	}
	return replaceFile(path, data)
}

func isCorrupt(err error) bool {
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	return errors.As(err, &syntaxErr) || errors.As(err, &typeErr)
}

func backUpHistory() error {
	path := getHistoryFilePath()
	return os.Rename(path, path+"."+time.Now().Format("20060102-150405.000")+".bak")
}

// replaceFile writes data beside path and renames it over, so that an
// interrupted write never leaves a truncated file.
func replaceFile(path string, data []byte) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			// The write error is what matters; the leftover file is harmless.
			_ = os.Remove(tmp.Name())
		}
	}()

	_, writeErr := tmp.Write(data)
	if err := errors.Join(writeErr, tmp.Sync(), tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

package journal

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

func (s *Store) SaveSnapshot(value any, now time.Time) (Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return Snapshot{}, fmt.Errorf("journal is closed")
	}
	snapshot, err := NewSnapshot(s.sequence+1, s.sequence, value, now)
	if err != nil {
		return Snapshot{}, err
	}
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		return Snapshot{}, fmt.Errorf("encode snapshot: %w", err)
	}
	temporary, err := os.CreateTemp(s.directory, "snapshot-*.tmp")
	if err != nil {
		return Snapshot{}, fmt.Errorf("create snapshot temp file: %w", err)
	}
	temporaryName := temporary.Name()
	remove := true
	defer func() {
		if remove {
			os.Remove(temporaryName)
		}
	}()
	if _, err := temporary.Write(encoded); err != nil {
		temporary.Close()
		return Snapshot{}, fmt.Errorf("write snapshot: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return Snapshot{}, fmt.Errorf("sync snapshot: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return Snapshot{}, fmt.Errorf("close snapshot: %w", err)
	}
	if err := os.Rename(temporaryName, s.snapshotPath); err != nil {
		return Snapshot{}, fmt.Errorf("replace snapshot: %w", err)
	}
	remove = false
	if err := syncDirectory(s.directory); err != nil {
		return Snapshot{}, err
	}
	return snapshot, nil
}

func (s *Store) LoadSnapshot(target any) (Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	encoded, err := os.ReadFile(s.snapshotPath)
	if err != nil {
		return Snapshot{}, err
	}
	var snapshot Snapshot
	if err := json.Unmarshal(encoded, &snapshot); err != nil {
		return Snapshot{}, fmt.Errorf("decode snapshot: %w", err)
	}
	if err := snapshot.Decode(target); err != nil {
		return Snapshot{}, fmt.Errorf("decode snapshot payload: %w", err)
	}
	return snapshot, nil
}

func (s *Store) HasSnapshot() bool {
	_, err := os.Stat(s.snapshotPath)
	return err == nil
}

func (s *Store) Reset() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, path := range []string{s.eventsPath, s.snapshotPath} {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove %s: %w", filepath.Base(path), err)
		}
	}
	s.sequence = 0
	file, err := os.OpenFile(s.eventsPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("reopen event log: %w", err)
	}
	s.events = file
	s.closed = false
	return nil
}

func syncDirectory(path string) error {
	directory, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open snapshot directory: %w", err)
	}
	defer directory.Close()
	if err := directory.Sync(); err != nil {
		if runtime.GOOS == "windows" && errors.Is(err, os.ErrPermission) {
			return nil
		}
		return fmt.Errorf("sync snapshot directory: %w", err)
	}
	return nil
}

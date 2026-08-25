package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

type Store struct {
	mu           sync.Mutex
	directory    string
	eventsPath   string
	snapshotPath string
	sequence     uint64
	events       *os.File
	closed       bool
}

func Open(directory string) (*Store, error) {
	if directory == "" {
		return nil, fmt.Errorf("journal directory is required")
	}
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return nil, fmt.Errorf("create journal directory: %w", err)
	}
	store := &Store{
		directory:    directory,
		eventsPath:   filepath.Join(directory, "events.jsonl"),
		snapshotPath: filepath.Join(directory, "snapshot.json"),
	}
	events, err := store.readEventsUnlocked()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if len(events) > 0 {
		store.sequence = events[len(events)-1].Sequence
	}
	file, err := os.OpenFile(store.eventsPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open event log for append: %w", err)
	}
	store.events = file
	return store, nil
}

func (s *Store) Directory() string {
	return s.directory
}

func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	return s.events.Close()
}

func (s *Store) Append(event Event) (Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return Event{}, fmt.Errorf("event log is closed")
	}
	event.Sequence = s.sequence + 1
	encoded, err := json.Marshal(event)
	if err != nil {
		return Event{}, fmt.Errorf("encode event: %w", err)
	}
	encoded = append(encoded, '\n')
	if _, err := s.events.Write(encoded); err != nil {
		return Event{}, fmt.Errorf("write event: %w", err)
	}
	if err := s.events.Sync(); err != nil {
		return Event{}, fmt.Errorf("sync event: %w", err)
	}
	s.sequence = event.Sequence
	return event, nil
}

func (s *Store) Events() ([]Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readEventsUnlocked()
}

func (s *Store) readEventsUnlocked() ([]Event, error) {
	file, err := os.Open(s.eventsPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []Event{}, nil
		}
		return nil, fmt.Errorf("open event log: %w", err)
	}
	defer file.Close()
	result := []Event{}
	reader := bufio.NewReader(file)
	for {
		line, readErr := reader.ReadBytes('\n')
		if len(line) > 0 {
			var event Event
			if err := json.Unmarshal(line, &event); err != nil {
				return nil, fmt.Errorf("decode event log: %w", err)
			}
			result = append(result, event)
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				break
			}
			return nil, fmt.Errorf("read event log: %w", readErr)
		}
	}
	return result, nil
}

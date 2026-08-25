package journal

import (
	"fmt"
	"sort"

	"github.com/google/uuid"
)

type ReplayGroup struct {
	CampaignID uuid.UUID
	Events     []Event
}

func (s *Store) Replay() ([]ReplayGroup, error) {
	events, err := s.Events()
	if err != nil {
		return nil, err
	}
	byCampaign := map[uuid.UUID][]Event{}
	lastSequence := uint64(0)
	for _, event := range events {
		if event.Sequence <= lastSequence {
			return nil, fmt.Errorf("journal sequence is not increasing at %d", event.Sequence)
		}
		lastSequence = event.Sequence
		byCampaign[event.CampaignID] = append(byCampaign[event.CampaignID], event)
	}
	ids := make([]uuid.UUID, 0, len(byCampaign))
	for id := range byCampaign {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		return ids[i].String() < ids[j].String()
	})
	groups := make([]ReplayGroup, 0, len(ids))
	for _, id := range ids {
		groups = append(groups, ReplayGroup{CampaignID: id, Events: append([]Event(nil), byCampaign[id]...)})
	}
	return groups, nil
}

func (s *Store) LastSequence() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sequence
}

func (s *Store) EventCount() (int, error) {
	events, err := s.Events()
	if err != nil {
		return 0, err
	}
	return len(events), nil
}

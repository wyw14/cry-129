package campaign

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/journal"
	"pulpflow/internal/model"
)

type Registry struct {
	mu        sync.RWMutex
	campaigns map[uuid.UUID]model.Campaign
	journal   *journal.Store
	now       func() time.Time
}

func NewRegistry(store *journal.Store, now func() time.Time) *Registry {
	if now == nil {
		now = time.Now
	}
	return &Registry{
		campaigns: map[uuid.UUID]model.Campaign{},
		journal:   store,
		now:       now,
	}
}

func (r *Registry) Create(line string, startChip, endChip int64, recipe uuid.UUID) (model.Campaign, error) {
	interval, err := model.NewInterval(line, startChip, endChip, r.now())
	if err != nil {
		return model.Campaign{}, err
	}
	campaign, err := model.NewCampaign(line, interval, recipe, r.now())
	if err != nil {
		return model.Campaign{}, err
	}
	if r.journal != nil {
		event, eventErr := journal.NewEvent("campaign.created", campaign.ID, campaign.OperationID, campaign, r.now())
		if eventErr != nil {
			return model.Campaign{}, eventErr
		}
		if _, appendErr := r.journal.Append(event); appendErr != nil {
			return model.Campaign{}, appendErr
		}
	}
	r.mu.Lock()
	r.campaigns[campaign.ID] = campaign.Clone()
	r.mu.Unlock()
	return campaign.Clone(), nil
}

func (r *Registry) Get(id uuid.UUID) (model.Campaign, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	campaign, ok := r.campaigns[id]
	return campaign.Clone(), ok
}

func (r *Registry) List() []model.Campaign {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]model.Campaign, 0, len(r.campaigns))
	for _, campaign := range r.campaigns {
		result = append(result, campaign.Clone())
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})
	return result
}

func (r *Registry) Replace(campaign model.Campaign) error {
	if err := campaign.Validate(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.campaigns[campaign.ID]; !exists {
		return fmt.Errorf("campaign %s does not exist", campaign.ID)
	}
	r.campaigns[campaign.ID] = campaign.Clone()
	return nil
}

func (r *Registry) Snapshot() map[uuid.UUID]model.Campaign {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make(map[uuid.UUID]model.Campaign, len(r.campaigns))
	for id, campaign := range r.campaigns {
		result[id] = campaign.Clone()
	}
	return result
}

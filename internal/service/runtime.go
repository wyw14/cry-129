package service

import (
	"context"
	"fmt"
	"time"

	"pulpflow/internal/bleach"
	"pulpflow/internal/blow"
	"pulpflow/internal/campaign"
	"pulpflow/internal/chipfeed"
	"pulpflow/internal/digester"
	"pulpflow/internal/interlock"
	"pulpflow/internal/journal"
	"pulpflow/internal/liquor"
	"pulpflow/internal/quality"
	"pulpflow/internal/sensor"
	"pulpflow/internal/washer"
)

type Config struct {
	DataDirectory string
	Clock         func() time.Time
	WashExecutor  washer.Executor
}

type Runtime struct {
	Store      *journal.Store
	Campaigns  *campaign.Registry
	Interlocks *interlock.Board
	Arbiter    *interlock.Arbiter
	ChipFeed   *chipfeed.Coordinator
	Blow       *blow.Coordinator
	Digesters  *digester.Coordinator
	Sensors    *sensor.Store
	Receiver   *sensor.Receiver
	Quality    *quality.Coordinator
	Bleach     *bleach.Coordinator
	Liquor     *liquor.Coordinator
	Washer     *washer.Coordinator
	Book       *OperationBook
	now        func() time.Time
	cancel     context.CancelFunc
	started    bool
}

func New(config Config) (*Runtime, error) {
	if config.DataDirectory == "" {
		return nil, fmt.Errorf("data directory is required")
	}
	now := config.Clock
	if now == nil {
		now = time.Now
	}
	store, err := journal.Open(config.DataDirectory)
	if err != nil {
		return nil, err
	}
	board := interlock.NewBoard()
	arbiter := interlock.NewArbiter(now)
	blowCoordinator := blow.NewCoordinator(arbiter, store, now)
	if _, err := blowCoordinator.AddTank("BT-01", 250); err != nil {
		return nil, err
	}
	if _, err := blowCoordinator.AddTank("BT-02", 250); err != nil {
		return nil, err
	}
	digesterCoordinator := digester.NewCoordinator(blowCoordinator, store, now)
	if _, err := digesterCoordinator.Add("DG-01"); err != nil {
		return nil, err
	}
	if _, err := digesterCoordinator.Add("DG-02"); err != nil {
		return nil, err
	}
	sensorStore := sensor.NewStore()
	receiver := sensor.NewReceiver(sensorStore, now)
	for _, source := range []string{"cook-temperature", "cook-pressure", "cook-alkali", "bleach-residual", "lab-brightness", "online-spectrum"} {
		if _, err := receiver.RegisterSource(source); err != nil {
			return nil, err
		}
	}
	if config.WashExecutor == nil {
		config.WashExecutor = &washer.MemoryExecutor{Failures: map[string]error{}}
	}
	runtime := &Runtime{
		Store:      store,
		Campaigns:  campaign.NewRegistry(store, now),
		Interlocks: board,
		Arbiter:    arbiter,
		ChipFeed:   chipfeed.NewCoordinator(board, now),
		Blow:       blowCoordinator,
		Digesters:  digesterCoordinator,
		Sensors:    sensorStore,
		Receiver:   receiver,
		Quality:    quality.NewCoordinator(now),
		Bleach:     bleach.NewCoordinator(now),
		Liquor:     liquor.NewCoordinator(board, store, now),
		Washer:     washer.NewCoordinator(config.WashExecutor, now),
		Book:       NewOperationBook(),
		now:        now,
	}
	return runtime, nil
}

func (r *Runtime) Start(ctx context.Context) error {
	if r.started {
		return fmt.Errorf("runtime is already started")
	}
	workerContext, cancel := context.WithCancel(ctx)
	r.cancel = cancel
	if err := r.Recover(); err != nil {
		cancel()
		return err
	}
	r.started = true
	go r.watch(workerContext)
	return nil
}

func (r *Runtime) watch(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.recordExpiredLeases()
		}
	}
}

func (r *Runtime) Stop() error {
	if !r.started {
		return nil
	}
	if r.cancel != nil {
		r.cancel()
	}
	if err := r.Save(); err != nil {
		return err
	}
	if err := r.Store.Close(); err != nil {
		return err
	}
	r.started = false
	return nil
}

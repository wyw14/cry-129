package liquor

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/interlock"
	"pulpflow/internal/model"
	"pulpflow/internal/quality"
)

func newTestCampaign(t *testing.T) model.Campaign {
	t.Helper()
	interval, err := model.NewInterval("L1", 1, 100, time.Now())
	if err != nil {
		t.Fatalf("interval: %v", err)
	}
	campaign, err := model.NewCampaign("L1", interval, uuid.New(), time.Now())
	if err != nil {
		t.Fatalf("campaign: %v", err)
	}
	return campaign
}

func newActiveRelease(campaign model.Campaign) quality.Release {
	// Two accepted votes from distinct sources release the sample.
	votes := []quality.Vote{
		{MeasurementID: uuid.New(), SourceID: uuid.New(), Kind: "brightness", Accepted: true},
		{MeasurementID: uuid.New(), SourceID: uuid.New(), Kind: "spectrum", Accepted: true},
	}
	release, _ := quality.NewRelease(campaign.ID, campaign.Interval.ID, uuid.New(), campaign.RecipeRevision, votes, time.Now())
	return release
}

// TestRouteConnectStateRequiresConnecting pins the model-level invariant
// directly: Connect is only legal from RouteConnecting, which is reachable
// only after MarkIsolated confirms the old branch is isolated AND pressure is
// stable. Accepting RouteIsolating here is the diversion-ordering defect
// (recovery main opens while the old fiber bypass is still flowing).
func TestRouteConnectStateRequiresConnecting(t *testing.T) {
	now := time.Now()
	route, err := NewRoute(uuid.New(), uuid.New(), "FV-L1", "RV-L1", now)
	if err != nil {
		t.Fatalf("new route: %v", err)
	}

	// Request -> isolating, pressure not yet stable.
	route, err = route.Request(DirectionRecovery, now)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if route.State != RouteIsolating || route.PressureStable {
		t.Fatalf("state=%s stable=%v, want isolating/unstable", route.State, route.PressureStable)
	}

	// Connecting straight from isolating must be rejected by the state machine.
	if _, err := route.Connect(now); err == nil {
		t.Fatal("Connect from RouteIsolating succeeded; recovery main opened before isolation")
	}

	// MarkIsolated requires pressure stability; unstable is rejected.
	if _, err := route.MarkIsolated(false, now); err == nil {
		t.Fatal("MarkIsolated accepted unstable pressure")
	}

	// Stable pressure advances to RouteConnecting, the only legal Connect entry.
	route, err = route.MarkIsolated(true, now)
	if err != nil {
		t.Fatalf("MarkIsolated: %v", err)
	}
	if route.State != RouteConnecting || !route.PressureStable {
		t.Fatalf("state=%s stable=%v, want connecting/stable", route.State, route.PressureStable)
	}
	connected, err := route.Connect(now)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if connected.State != RouteStable || connected.Direction != DirectionRecovery {
		t.Fatalf("connected state=%s direction=%s, want stable/recovery", connected.State, connected.Direction)
	}
}

// TestCoordinatorDiversionSequenceEnforcesOrder exercises the full coordinator
// path: when washing differential pressure rises and black liquor is diverted
// to recovery, the recovery main must not open until the old fiber branch is
// isolated AND pressure has stabilized. It also guards that a rejected connect
// leaves no "recovery valve open" entry on the interlock batch record, which is
// the misleading evidence the operator sees when checking the safety interlock
// batch log.
func TestCoordinatorDiversionSequenceEnforcesOrder(t *testing.T) {
	now := time.Now
	board := interlock.NewBoard()
	c := NewCoordinator(board, nil, now)

	campaign := newTestCampaign(t)
	release := newActiveRelease(campaign)
	sourceValve := "FV-L1"
	recoveryValve := "RV-L1"

	if _, err := c.Prepare(campaign, sourceValve, recoveryValve); err != nil {
		t.Fatalf("prepare: %v", err)
	}

	// Pressure-rise trigger: request diversion to recovery. The route enters
	// the isolating state with the old branch still flowing.
	if _, err := c.Request(campaign.ID, DirectionRecovery); err != nil {
		t.Fatalf("request: %v", err)
	}

	route, ok := c.Route(campaign.ID)
	if !ok {
		t.Fatal("route missing")
	}
	if route.State != RouteIsolating {
		t.Fatalf("state = %s, want isolating", route.State)
	}

	// The recovery main must NOT connect before isolation completes. With the
	// source valve not yet recorded closed, this is blocked by the interlock
	// guard; with it recorded but pressure unstable, by the state machine.
	if _, err := c.Connect(campaign.ID, release); err == nil {
		t.Fatal("connect from isolating state succeeded; recovery main opened before isolation")
	}
	// A rejected connect must leave no trace of the recovery valve being open
	// on the interlock batch record.
	if proof, ok := board.Proof(recoveryValve); ok {
		t.Fatalf("recovery valve recorded as %s on interlock board after rejected connect", proof.State)
	}

	// Isolation attempted with pressure still unstable must be rejected.
	if _, err := c.Isolate(campaign.ID, false); err == nil {
		t.Fatal("isolate accepted unstable pressure")
	}
	// Even with the source valve closed on the board by the attempt above,
	// connecting must still fail because pressure has not stabilized.
	if _, err := c.Connect(campaign.ID, release); err == nil {
		t.Fatal("connect succeeded with pressure unstable; recovery main opened before pressure stability")
	}
	if proof, ok := board.Proof(recoveryValve); ok {
		t.Fatalf("recovery valve recorded as %s after unstable-pressure connect", proof.State)
	}

	// Old branch isolated AND pressure stable -> connection may proceed.
	if _, err := c.Isolate(campaign.ID, true); err != nil {
		t.Fatalf("isolate: %v", err)
	}
	route, _ = c.Route(campaign.ID)
	if route.State != RouteConnecting {
		t.Fatalf("state = %s, want connecting", route.State)
	}
	if !route.PressureStable {
		t.Fatal("pressure not marked stable after isolation")
	}

	// Source valve must be recorded closed before the recovery valve opens.
	sourceProof, ok := board.Proof(sourceValve)
	if !ok || sourceProof.State != interlock.DeviceClosed {
		t.Fatalf("source valve proof = %+v, want closed", sourceProof)
	}

	connected, err := c.Connect(campaign.ID, release)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if connected.State != RouteStable {
		t.Fatalf("state = %s, want stable", connected.State)
	}
	if connected.Direction != DirectionRecovery {
		t.Fatalf("direction = %s, want recovery", connected.Direction)
	}

	recoveryProof, ok := board.Proof(recoveryValve)
	if !ok || recoveryProof.State != interlock.DeviceOpen {
		t.Fatalf("recovery valve proof = %+v, want open after successful connect", recoveryProof)
	}
}

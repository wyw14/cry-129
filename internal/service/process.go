package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"pulpflow/internal/bleach"
	"pulpflow/internal/interlock"
	"pulpflow/internal/liquor"
	"pulpflow/internal/model"
	"pulpflow/internal/quality"
	"pulpflow/internal/sensor"
	"pulpflow/internal/washer"
)

type MeasurementInput struct {
	Source      string                `json:"source"`
	Kind        model.MeasurementKind `json:"kind"`
	Value       float64               `json:"value"`
	Unit        string                `json:"unit"`
	ObservedAt  time.Time             `json:"observed_at"`
	DerivedFrom *int                  `json:"derived_from,omitempty"`
}

type ProcessRequest struct {
	Action         string                `json:"action"`
	Digester       string                `json:"digester,omitempty"`
	Tank           string                `json:"tank,omitempty"`
	Rate           float64               `json:"rate,omitempty"`
	Amount         float64               `json:"amount,omitempty"`
	Direction      liquor.Direction      `json:"direction,omitempty"`
	PressureStable bool                  `json:"pressure_stable,omitempty"`
	RecipeName     string                `json:"recipe_name,omitempty"`
	Stages         []bleach.Stage        `json:"stages,omitempty"`
	Recipe         *bleach.Recipe        `json:"recipe,omitempty"`
	Measurements   []MeasurementInput    `json:"measurements,omitempty"`
	SampleID       uuid.UUID             `json:"sample_id,omitempty"`
	Device         string                `json:"device,omitempty"`
	From           interlock.DeviceState `json:"from,omitempty"`
	To             interlock.DeviceState `json:"to,omitempty"`
}

func (r *Runtime) Commission(campaign model.Campaign) error {
	if campaign.Interval.Size() <= 0 || !campaign.Interval.Contains(campaign.Interval.StartChip) {
		return fmt.Errorf("campaign chip interval is invalid")
	}
	if _, err := r.ChipFeed.Prepare(campaign, "CV-"+campaign.Line); err != nil {
		return err
	}
	if _, err := r.Liquor.Prepare(campaign, "FV-"+campaign.Line, "RV-"+campaign.Line); err != nil {
		return err
	}
	digesterName := ""
	for _, candidate := range []string{"DG-01", "DG-02"} {
		state, ok := r.Digesters.State(candidate)
		if ok && (state.State == "idle" || state.State == "complete") {
			digesterName = candidate
			break
		}
	}
	if digesterName == "" {
		return fmt.Errorf("no digester is available")
	}
	if _, err := r.Digesters.Assign(digesterName, campaign); err != nil {
		return err
	}
	_, err := r.Campaigns.SetAttribute(campaign.ID, "digester", digesterName)
	return err
}

func (r *Runtime) ProcessCampaign(ctx context.Context, campaignID uuid.UUID, request ProcessRequest) (any, error) {
	campaign, ok := r.Campaigns.Get(campaignID)
	if !ok {
		return nil, fmt.Errorf("campaign %s does not exist", campaignID)
	}
	digesterName := request.Digester
	if digesterName == "" {
		digesterName = campaign.Attributes["digester"]
	}
	switch request.Action {
	case "chip-stop":
		return r.ChipFeed.Stop(campaignID, uuid.New(), true)
	case "chip-restart":
		state, err := r.ChipFeed.Restart(campaignID)
		if err != nil {
			return nil, err
		}
		campaign = campaign.NextEpoch(r.now())
		if err := r.Campaigns.Replace(campaign); err != nil {
			return nil, err
		}
		return state, nil
	case "chip-start":
		return r.ChipFeed.Start(campaignID, request.Rate)
	case "cook-start":
		return r.Digesters.StartCook(digesterName)
	case "cook-complete":
		measurements, err := r.receiveMeasurements(campaign, request.Measurements)
		if err != nil {
			return nil, err
		}
		if err := quality.CookProfileWindow(measurements); err != nil {
			return nil, err
		}
		profile, err := model.NewProcessProfile(campaign, measurements, r.now())
		if err != nil {
			return nil, err
		}
		return r.Digesters.CompleteCook(digesterName, profile)
	case "blow-start":
		return r.Digesters.BeginBlow(digesterName, request.Tank)
	case "blow-transfer":
		return r.Digesters.Transfer(digesterName, request.Amount)
	case "blow-complete":
		return r.Digesters.CompleteBlow(digesterName)
	case "wash-start":
		return r.StartWash(ctx, campaignID)
	case "wash-status":
		sequence, ok := r.Washer.State(campaignID)
		if !ok {
			return nil, fmt.Errorf("wash sequence does not exist")
		}
		current, _ := sequence.CurrentStep()
		return map[string]any{"current": current, "result": washer.Aggregate(sequence, r.Interlocks)}, nil
	case "wash-wait":
		return r.Washer.Wait(campaignID)
	case "bleach-recipe":
		recipe, err := r.Bleach.ApproveRecipe(request.RecipeName, request.Stages)
		if err != nil {
			return nil, err
		}
		campaign.RecipeRevision = recipe.RevisionID
		if err := r.Campaigns.Replace(campaign); err != nil {
			return nil, err
		}
		return recipe, nil
	case "bleach-recipes":
		return r.Bleach.Recipes(), nil
	case "bleach-recover":
		if request.Recipe == nil {
			return nil, fmt.Errorf("bleach recovery recipe is required")
		}
		return r.RecoverBleach(BleachRecovery{Campaign: campaign, Recipe: *request.Recipe, DoseNow: request.Amount > 0})
	case "bleach-start":
		return r.Bleach.Start(campaign)
	case "bleach-dose":
		return r.Bleach.Dose(campaignID)
	case "bleach-observe":
		measurements, err := r.receiveMeasurements(campaign, request.Measurements)
		if err != nil {
			return nil, err
		}
		var run any
		for _, measurement := range measurements {
			run, err = r.Bleach.Observe(campaignID, measurement)
			if err != nil {
				return nil, err
			}
		}
		return run, nil
	case "bleach-complete":
		run, ok := r.Bleach.Run(campaignID)
		if !ok {
			return nil, fmt.Errorf("bleach run does not exist")
		}
		if _, err := quality.ResidualWindow(run.Measurements, time.Minute, time.Minute); err != nil {
			return nil, err
		}
		return r.Bleach.CompleteStage(campaignID)
	case "quality-release":
		return r.releaseQuality(campaign, request.Measurements)
	case "quality-correct":
		measurements, err := r.receiveMeasurements(campaign, request.Measurements)
		if err != nil {
			return nil, err
		}
		corrected, notice, err := r.Receiver.CorrectSample(request.SampleID, measurements)
		if err != nil {
			return nil, err
		}
		release, err := r.Quality.HandleRevision(notice)
		return map[string]any{"sample": corrected, "release": release}, err
	case "liquor-request":
		if request.Direction != liquor.DirectionRecovery && request.Direction != liquor.DirectionDrain && request.Direction != liquor.DirectionFiber {
			return nil, fmt.Errorf("liquor direction is invalid")
		}
		return r.Liquor.Request(campaignID, request.Direction)
	case "liquor-isolate":
		return r.Liquor.Isolate(campaignID, request.PressureStable)
	case "liquor-connect":
		release, ok := r.Quality.Current(campaignID)
		if !ok {
			return nil, fmt.Errorf("quality release does not exist")
		}
		if err := r.Bleach.AllowFlow(campaignID, release); err != nil {
			return nil, err
		}
		return r.Liquor.Connect(campaignID, release)
	case "interlock":
		if !validDeviceState(request.From) || !validDeviceState(request.To) {
			return nil, fmt.Errorf("interlock state is invalid")
		}
		if err := interlock.RecordTransition(r.Interlocks, request.Device, request.From, request.To, campaign.Epoch, r.now()); err != nil {
			return nil, err
		}
		proof, _ := r.Interlocks.Proof(request.Device)
		return proof, nil
	default:
		return nil, fmt.Errorf("process action %q is not supported", request.Action)
	}
}

func (r *Runtime) receiveMeasurements(campaign model.Campaign, inputs []MeasurementInput) ([]model.Measurement, error) {
	measurements := make([]model.Measurement, 0, len(inputs))
	for _, input := range inputs {
		if !validMeasurementKind(input.Kind) {
			return nil, fmt.Errorf("measurement kind %q is invalid", input.Kind)
		}
		if input.DerivedFrom != nil {
			index := *input.DerivedFrom
			if index < 0 || index >= len(measurements) {
				return nil, fmt.Errorf("derived measurement source index is invalid")
			}
			measurements = append(measurements, model.DerivedMeasurement(measurements[index], input.Kind, input.Value, input.Unit))
			continue
		}
		measurement, err := r.Receiver.Receive(campaign, input.Source, input.Kind, input.Value, input.Unit, input.ObservedAt)
		if err != nil {
			return nil, err
		}
		measurements = append(measurements, measurement)
	}
	return measurements, nil
}

func validMeasurementKind(kind model.MeasurementKind) bool {
	switch kind {
	case model.MeasurementTemperature, model.MeasurementPressure, model.MeasurementAlkali, model.MeasurementResidual, model.MeasurementSpectrum, model.MeasurementKappa, model.MeasurementBrightness:
		return true
	default:
		return false
	}
}

func validDeviceState(state interlock.DeviceState) bool {
	switch state {
	case interlock.DeviceUnknown, interlock.DeviceStopped, interlock.DeviceRunning, interlock.DeviceOpen, interlock.DeviceClosed, interlock.DevicePending, interlock.DeviceFailed:
		return true
	default:
		return false
	}
}

func (r *Runtime) releaseQuality(campaign model.Campaign, inputs []MeasurementInput) (any, error) {
	measurements, err := r.receiveMeasurements(campaign, inputs)
	if err != nil {
		return nil, err
	}
	if len(sensor.MeasurementsBySource(measurements)) < 2 || len(sensor.LatestByKind(measurements)) < 1 {
		return nil, fmt.Errorf("quality evidence is incomplete")
	}
	sample, err := r.Receiver.SubmitSample(campaign, measurements)
	if err != nil {
		return nil, err
	}
	if _, ok := r.Receiver.Source(inputs[0].Source); !ok {
		return nil, fmt.Errorf("measurement source is missing")
	}
	if len(r.Sensors.CampaignSamples(campaign.ID)) == 0 {
		return nil, fmt.Errorf("sample was not stored")
	}
	release, err := r.Quality.AcceptLabResult(campaign, sample)
	return map[string]any{"sample": sample, "release": release}, err
}

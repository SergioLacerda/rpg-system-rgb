package app

import (
	"encoding/json"
	"maps"
	"slices"

	"github.com/SergioLacerda/rpg-system-rgb/internal/components/core"
)

// The types below are the public `--format json` output of `rgb encounter run`.
type encounterReport struct {
	Schema      string                   `json:"schema"`
	EncounterID string                   `json:"encounter_id"`
	Steps       []encounterReportStep    `json:"steps"`
	Characters  []encounterReportFighter `json:"characters"`
	Objective   *encounterReportOutcome  `json:"objective,omitempty"`
}

type encounterReportStep struct {
	Index      int                  `json:"index"`
	Round      int                  `json:"round"`
	Actor      string               `json:"actor"`
	Target     string               `json:"target"`
	Status     string               `json:"status"`
	Resolution *encounterResolution `json:"resolution,omitempty"`
	Error      string               `json:"error,omitempty"`
}

type encounterResolution struct {
	ActingValue   int          `json:"acting_value"`
	Modifier      int          `json:"modifier"`
	OpposingValue int          `json:"opposing_value"`
	Margin        int          `json:"margin"`
	Outcome       core.Outcome `json:"outcome"`
}

type encounterReportFighter struct {
	ID     string        `json:"id"`
	Health encounterPool `json:"health"`
	Shield encounterPool `json:"shield"`
	Armor  int           `json:"armor"`
	States []string      `json:"states"`
}

type encounterPool struct {
	Current int `json:"current"`
	Max     int `json:"max"`
}

type encounterReportOutcome struct {
	Succeeded     bool   `json:"succeeded"`
	ResolvedRound int    `json:"resolved_round"`
	FailureReason string `json:"failure_reason,omitempty"`
}

func renderEncounterJSON(run encounterRun) (string, error) {
	report := encounterReport{
		Schema:      encounterResultSchema,
		EncounterID: run.encounter.ID,
		Objective:   reportOutcome(run.result.Objective),
	}
	for i, step := range run.result.Steps {
		report.Steps = append(report.Steps, reportStep(i+1, run.encounter.Actions[i], step))
	}
	for _, id := range slices.Sorted(maps.Keys(run.characters)) {
		report.Characters = append(report.Characters, reportFighter(run.characters[id]))
	}
	out, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", err
	}
	return string(out) + "\n", nil
}

func reportStep(index int, action core.Action, step core.EncounterStep) encounterReportStep {
	entry := encounterReportStep{Index: index, Round: step.Round, Actor: action.Actor, Target: action.Target}
	if step.Error != "" {
		entry.Status, entry.Error = "unresolved", step.Error
		return entry
	}
	resolution := encounterResolution(*step.Resolution)
	entry.Status, entry.Resolution = "resolved", &resolution
	return entry
}

func reportFighter(character *core.Character) encounterReportFighter {
	resources := character.Resources
	return encounterReportFighter{
		ID:     character.ID,
		Health: encounterPool{Current: resources.CurrentHealth, Max: resources.MaxHealth},
		Shield: encounterPool{Current: resources.CurrentShield, Max: resources.MaxShield},
		Armor:  resources.Armor,
		States: sortedStates(character),
	}
}

// reportOutcome is nil without a declared objective, and omits the failure
// reason on success.
func reportOutcome(objective core.ObjectiveOutcome) *encounterReportOutcome {
	if !objective.Declared {
		return nil
	}
	outcome := &encounterReportOutcome{Succeeded: objective.Succeeded, ResolvedRound: objective.ResolvedRound}
	if !objective.Succeeded {
		outcome.FailureReason = objective.FailureReason
	}
	return outcome
}

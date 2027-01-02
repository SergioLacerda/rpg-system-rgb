package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/SergioLacerda/rpg-system-rgb/internal/components/core"
)

const (
	encounterSchema       = "rgb-encounter/0.1"
	encounterResultSchema = "rgb-encounter-result/0.1"
)

// The types below are the public file format of `rgb encounter run`. They are
// kept apart from core so internal changes do not alter the format by accident.
type encounterFile struct {
	Schema     string               `json:"schema"`
	Characters []encounterCharacter `json:"characters"`
	Encounter  encounterScript      `json:"encounter"`
}

type encounterCharacter struct {
	ID      string           `json:"id"`
	Name    string           `json:"name"`
	Vectors encounterVectors `json:"vectors"`
	Armor   int              `json:"armor"`
}

// encounterVectors uses pointers to tell a missing vector from zero.
type encounterVectors struct {
	R *int `json:"R"`
	G *int `json:"G"`
	B *int `json:"B"`
}

type encounterScript struct {
	ID        string              `json:"id"`
	Name      string              `json:"name"`
	Actions   []encounterAction   `json:"actions"`
	Objective *encounterObjective `json:"objective"`
}

type encounterAction struct {
	Actor             string           `json:"actor"`
	Target            string           `json:"target"`
	PrimaryVector     core.Vector      `json:"primary_vector"`
	SecondaryVector   core.Vector      `json:"secondary_vector"`
	Procedure         core.Procedure   `json:"procedure"`
	DefenseProcedure  core.Procedure   `json:"defense_procedure"`
	Intent            string           `json:"intent"`
	TargetStateChange core.State       `json:"target_state_change"`
	Consequence       string           `json:"consequence"`
	Round             int              `json:"round"`
	Damage            *encounterDamage `json:"damage"`
}

type encounterDamage struct {
	Source      core.ImpactSource `json:"source"`
	WeaponValue int               `json:"weapon_value"`
	Penetration int               `json:"penetration"`
}

type encounterObjective struct {
	DeadlineRounds int        `json:"deadline_rounds"`
	Target         string     `json:"target"`
	RequiredState  core.State `json:"required_state"`
	FailureReason  string     `json:"failure_reason"`
}

// encounterRun is an executed encounter: the script, the characters in their
// final state, and the engine result.
type encounterRun struct {
	encounter  core.Encounter
	characters map[string]*core.Character
	result     core.EncounterResult
}

// RunEncounterFile reads an encounter JSON file, runs it through the rules
// engine and renders the result in the given format. Malformed files are
// errors; actions the engine cannot resolve are reported in the output.
func RunEncounterFile(path, format string) (string, error) {
	raw, err := os.ReadFile(path) //nolint:gosec // G304: path is a caller-supplied encounter file, by design
	if err != nil {
		return "", err
	}
	file, err := decodeEncounterFile(raw)
	if err != nil {
		return "", fmt.Errorf("invalid encounter JSON %q: %w", path, err)
	}
	run, err := runEncounterFile(file)
	if err != nil {
		return "", fmt.Errorf("invalid encounter file %q: %w", path, err)
	}
	if format == "json" {
		return renderEncounterJSON(run)
	}
	return renderEncounterText(run), nil
}

// decodeEncounterFile rejects unknown fields and trailing content, so a typo
// is not silently replaced by a default.
func decodeEncounterFile(raw []byte) (encounterFile, error) {
	var file encounterFile
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&file); err != nil {
		return encounterFile{}, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return encounterFile{}, fmt.Errorf("unexpected content after the encounter object")
	}
	if file.Schema != encounterSchema {
		return encounterFile{}, fmt.Errorf("unsupported schema %q (want %s)", file.Schema, encounterSchema)
	}
	return file, nil
}

func runEncounterFile(file encounterFile) (encounterRun, error) {
	characters, err := buildCharacters(file.Characters)
	if err != nil {
		return encounterRun{}, err
	}
	encounter := file.Encounter.toCore()
	if err := checkObjectiveTarget(characters, encounter.Objective); err != nil {
		return encounterRun{}, err
	}
	result, err := core.RunEncounter(characters, encounter)
	if err != nil {
		return encounterRun{}, err
	}
	return encounterRun{encounter: encounter, characters: characters, result: result}, nil
}

func buildCharacters(entries []encounterCharacter) (map[string]*core.Character, error) {
	if len(entries) == 0 {
		return nil, fmt.Errorf("characters must be non-empty")
	}
	characters := map[string]*core.Character{}
	for _, entry := range entries {
		if characters[entry.ID] != nil {
			return nil, fmt.Errorf("duplicate character id %q", entry.ID)
		}
		character, err := entry.toCore()
		if err != nil {
			return nil, err
		}
		characters[entry.ID] = &character
	}
	return characters, nil
}

func (entry encounterCharacter) toCore() (core.Character, error) {
	vectors := entry.Vectors
	if vectors.R == nil || vectors.G == nil || vectors.B == nil {
		return core.Character{}, fmt.Errorf("character %q must declare vectors R, G and B", entry.ID)
	}
	if entry.Armor < 0 {
		return core.Character{}, fmt.Errorf("character %q armor must be non-negative", entry.ID)
	}
	character, err := core.NewCharacter(entry.ID, entry.Name, core.Vectors{R: *vectors.R, G: *vectors.G, B: *vectors.B}, nil)
	if err != nil {
		return core.Character{}, fmt.Errorf("character %q invalid: %w", entry.ID, err)
	}
	character.Resources.Armor = entry.Armor
	return character, nil
}

func (script encounterScript) toCore() core.Encounter {
	encounter := core.Encounter{ID: script.ID, Name: script.Name}
	for _, action := range script.Actions {
		encounter.Actions = append(encounter.Actions, action.toCore())
	}
	if script.Objective != nil {
		objective := core.Objective(*script.Objective)
		encounter.Objective = &objective
	}
	return encounter
}

func (action encounterAction) toCore() core.Action {
	converted := core.Action{
		Actor:             action.Actor,
		Target:            action.Target,
		PrimaryVector:     action.PrimaryVector,
		SecondaryVector:   action.SecondaryVector,
		Procedure:         action.Procedure,
		DefenseProcedure:  action.DefenseProcedure,
		Intent:            action.Intent,
		TargetStateChange: action.TargetStateChange,
		Consequence:       action.Consequence,
		Round:             action.Round,
	}
	if action.Damage != nil {
		damage := core.ActionDamage(*action.Damage)
		converted.Damage = &damage
	}
	return converted
}

// checkObjectiveTarget catches a mistyped target, which the engine would
// otherwise report as a failed objective.
func checkObjectiveTarget(characters map[string]*core.Character, objective *core.Objective) error {
	if objective == nil || objective.Target == "" || characters[objective.Target] != nil {
		return nil
	}
	return fmt.Errorf("objective target %q is not a declared character", objective.Target)
}

// sortedStates lists a character's states alphabetically, so output does not
// depend on map iteration order.
func sortedStates(character *core.Character) []string {
	states := []string{}
	for _, state := range slices.Sorted(maps.Keys(character.States)) {
		if character.States[state] {
			states = append(states, string(state))
		}
	}
	return states
}

func renderEncounterText(run encounterRun) string {
	var out strings.Builder
	fmt.Fprintf(&out, "Encounter: %s (%s)\n\nActions\n", run.encounter.Name, run.encounter.ID)
	for i, step := range run.result.Steps {
		writeStepText(&out, i+1, run.encounter.Actions[i], step)
	}
	out.WriteString("\nFinal state\n")
	for _, id := range slices.Sorted(maps.Keys(run.characters)) {
		writeCharacterText(&out, run.characters[id])
	}
	writeObjectiveText(&out, run.result.Objective)
	return out.String()
}

func writeStepText(out *strings.Builder, index int, action core.Action, step core.EncounterStep) {
	fmt.Fprintf(out, "%d. [round %d] %s -> %s", index, step.Round, action.Actor, action.Target)
	if step.Error != "" {
		fmt.Fprintf(out, ": unresolved: %s\n", step.Error)
		return
	}
	resolution := step.Resolution
	fmt.Fprintf(out, " (%s, %s vs %s): %d vs %d, margin %d, %s\n",
		action.PrimaryVector, action.Procedure, step.DefenseProcedure,
		resolution.ActingValue, resolution.OpposingValue, resolution.Margin, resolution.Outcome)
}

func writeCharacterText(out *strings.Builder, character *core.Character) {
	resources := character.Resources
	fmt.Fprintf(out, "- %s: health %d/%d, shield %d/%d", character.ID,
		resources.CurrentHealth, resources.MaxHealth, resources.CurrentShield, resources.MaxShield)
	if resources.Armor > 0 {
		fmt.Fprintf(out, ", armor %d", resources.Armor)
	}
	fmt.Fprintf(out, ", states: %s\n", strings.Join(sortedStates(character), ", "))
}

func writeObjectiveText(out *strings.Builder, objective core.ObjectiveOutcome) {
	switch {
	case !objective.Declared:
		out.WriteString("\nObjective: none\n")
	case objective.Succeeded:
		fmt.Fprintf(out, "\nObjective: succeeded in round %d\n", objective.ResolvedRound)
	default:
		fmt.Fprintf(out, "\nObjective: failed in round %d: %s\n", objective.ResolvedRound, objective.FailureReason)
	}
}

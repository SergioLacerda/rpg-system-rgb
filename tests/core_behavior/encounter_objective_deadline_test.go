package corebehavior

import (
	"testing"

	"github.com/SergioLacerda/rpg-system-rgb/internal/components/core"
)

// deadlineStep changes the researcher's state on the given round.
func deadlineStep(change core.State, round int) core.Action {
	return core.Action{
		Actor:             "runner",
		Target:            "researcher",
		PrimaryVector:     core.VectorG,
		Intent:            "change the researcher state",
		TargetStateChange: change,
		Procedure:         core.ProcedureReposition,
		Consequence:       "researcher state changes",
		Round:             round,
	}
}

func deadlineEncounter(required core.State, actions ...core.Action) core.Encounter {
	objective := evacuationObjective()
	objective.DeadlineRounds = 3
	objective.RequiredState = required
	return core.Encounter{ID: "deadline", Name: "Deadline", Actions: actions, Objective: objective}
}

func assertObjective(t *testing.T, result core.EncounterResult, succeeded bool, round int) {
	t.Helper()
	got := result.Objective
	if got.Succeeded != succeeded || got.ResolvedRound != round {
		t.Fatalf("objective got succeeded=%v round=%d want succeeded=%v round=%d",
			got.Succeeded, got.ResolvedRound, succeeded, round)
	}
	if !succeeded && got.FailureReason != evacuationFailureReason {
		t.Fatalf("failure reason got %q want %q", got.FailureReason, evacuationFailureReason)
	}
}

func TestEncounterObjectiveDeadline(t *testing.T) {
	gain := func(round int) core.Action { return deadlineStep(core.StateDistant, round) }
	other := func(round int) core.Action { return deadlineStep(core.StateGuarded, round) }
	missingActor := func(round int) core.Action {
		action := other(round)
		action.Actor = "ghost"
		return action
	}
	malformed := func(round int) core.Action {
		action := other(round)
		action.Intent = ""
		return action
	}
	// The runner's R 2 loses to the researcher's G 3.
	miss := func(round int) core.Action {
		action := gain(round)
		action.PrimaryVector = core.VectorR
		return action
	}

	cases := []struct {
		name      string
		required  core.State
		prior     core.State
		actions   []core.Action
		succeeded bool
		round     int
	}{
		{name: "obtained before the deadline", actions: []core.Action{gain(2)}, succeeded: true, round: 2},
		{name: "obtained on the deadline round", actions: []core.Action{gain(3)}, succeeded: true, round: 3},
		{name: "obtained one round late", actions: []core.Action{gain(4)}, round: 4},
		{name: "obtained two rounds late", actions: []core.Action{gain(5)}, round: 5},
		{name: "later action keeps round one", actions: []core.Action{gain(1), other(2)}, succeeded: true, round: 1},
		{name: "action after the deadline keeps success", actions: []core.Action{gain(2), other(5)}, succeeded: true, round: 2},
		{name: "prior state", prior: core.StateDistant, actions: []core.Action{other(5)}, succeeded: true, round: 1},
		{name: "healthy lost later", required: core.StateHealthy, actions: []core.Action{deadlineStep(core.StateInjured, 2)}, succeeded: true, round: 1},
		{name: "late then earlier round", actions: []core.Action{gain(5), other(2)}, round: 5},
		{name: "clock never goes back", actions: []core.Action{other(5), gain(2)}, round: 5},
		{name: "unspecified round", actions: []core.Action{gain(0)}, succeeded: true, round: 1},
		{name: "unspecified round after a later action", actions: []core.Action{other(2), gain(0)}, succeeded: true, round: 2},
		{name: "unresolved action advances the clock", actions: []core.Action{missingActor(5), gain(2)}, round: 5},
		{name: "malformed action keeps the clock", actions: []core.Action{malformed(5), gain(2)}, succeeded: true, round: 2},
		{name: "failed attempt then late", actions: []core.Action{miss(2), gain(4)}, round: 4},
		{name: "never obtained", actions: []core.Action{other(1)}, round: 3},
		{name: "obtained again later", actions: []core.Action{gain(2), gain(5)}, succeeded: true, round: 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			characters := evacuationCharacters(t)
			if tc.prior != "" {
				if err := characters["researcher"].AddState(tc.prior); err != nil {
					t.Fatal(err)
				}
			}
			required := tc.required
			if required == "" {
				required = core.StateDistant
			}
			result, err := core.RunEncounter(characters, deadlineEncounter(required, tc.actions...))
			if err != nil {
				t.Fatal(err)
			}
			assertObjective(t, result, tc.succeeded, tc.round)
		})
	}
}

// Damage can remove a required state mid-encounter; a state held or obtained
// by the deadline still counts.
func TestEncounterObjectiveSurvivesStateLostToDamage(t *testing.T) {
	for _, required := range []core.State{core.StateShielded, core.StateHealthy} {
		t.Run(string(required), func(t *testing.T) {
			attacker, target := damageCharacters(t)
			objective := &core.Objective{DeadlineRounds: 3, Target: "target", RequiredState: required, FailureReason: "lost"}
			first, second := shot(rifle(), ""), shot(rifle(), "")
			first.Round, second.Round = 2, 5

			result := runDamageEncounter(t, attacker, target, objective, first, second)

			if target.HasState(required) {
				t.Fatalf("damage must remove %s: %v", required, target.States)
			}
			if !result.Objective.Succeeded || result.Objective.ResolvedRound != 1 {
				t.Fatalf("objective got %+v want success on round 1", result.Objective)
			}
			if len(result.ActionResults) != 2 {
				t.Fatalf("actions after success must still resolve, got %d", len(result.ActionResults))
			}
		})
	}
}

// mirrors: tests/features/encounters/laboratory_evacuation.feature#Objective met on the deadline round succeeds
func TestObjectiveMetOnDeadlineRoundSucceedsFeatureExample(t *testing.T) {
	encounter := deadlineEncounter(core.StateDistant, deadlineStep(core.StateDistant, 4))
	encounter.Objective = evacuationObjective()

	result, err := core.RunEncounter(evacuationCharacters(t), encounter)
	if err != nil {
		t.Fatal(err)
	}
	assertObjective(t, result, true, 4)
}

// mirrors: tests/features/encounters/laboratory_evacuation.feature#Objective met after the deadline fails the encounter
func TestObjectiveMetAfterDeadlineFailsFeatureExample(t *testing.T) {
	encounter := deadlineEncounter(core.StateDistant, deadlineStep(core.StateDistant, 5))
	encounter.Objective = evacuationObjective()

	characters := evacuationCharacters(t)
	result, err := core.RunEncounter(characters, encounter)
	if err != nil {
		t.Fatal(err)
	}
	if !characters["researcher"].HasState(core.StateDistant) {
		t.Fatal("the action must still move the researcher to the exit after the deadline")
	}
	assertObjective(t, result, false, 5)
}

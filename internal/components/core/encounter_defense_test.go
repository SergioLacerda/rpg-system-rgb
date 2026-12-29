package core_test

import (
	"testing"

	"github.com/SergioLacerda/rpg-system-rgb/internal/components/core"
)

// TestRunEncounterOpposesWithTheDefendersProcedure locks who owns each
// procedure of an action: Procedure is what the actor does, and the target
// opposes with DefenseProcedure. An undeclared defense against an attack is
// G (docs/core/en/combat/attack_and_defense.md).
func TestRunEncounterOpposesWithTheDefendersProcedure(t *testing.T) {
	cases := []struct {
		name       string
		target     core.Vectors
		action     core.Procedure
		defense    core.Procedure
		vector     core.Vector
		wantMargin int
		wantState  bool
	}{
		{"attack defaults to G", core.Vectors{R: 5, G: 1, B: 2}, core.ProcedureAttack, "", core.VectorR, 2, true},
		{"attack fails against high G", core.Vectors{R: 1, G: 5, B: 2}, core.ProcedureAttack, "", core.VectorR, -2, false},
		{"attack ties with G", core.Vectors{R: 5, G: 3, B: 1}, core.ProcedureAttack, "", core.VectorR, 0, true},
		{"declared evade", core.Vectors{R: 5, G: 1, B: 2}, core.ProcedureAttack, core.ProcedureEvade, core.VectorR, 2, true},
		{"declared block", core.Vectors{R: 5, G: 1, B: 2}, core.ProcedureAttack, core.ProcedureBlock, core.VectorR, 1, true},
		{"declared interrupt", core.Vectors{R: 5, G: 1, B: 2}, core.ProcedureAttack, core.ProcedureInterrupt, core.VectorR, -2, false},
		{"non-attack keeps its own procedure", core.Vectors{R: 1, G: 3, B: 2}, core.ProcedureReposition, "", core.VectorG, 2, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			actor := core.Vectors{R: 3, G: 5, B: 1}
			result, target := runSingleAction(t, actor, tc.target, core.Action{
				PrimaryVector: tc.vector, Procedure: tc.action, DefenseProcedure: tc.defense,
			})
			if len(result.ActionResults) != 1 {
				t.Fatalf("expected 1 action result, got %d (%v)", len(result.ActionResults), result.UndefinedSteps)
			}
			if got := result.ActionResults[0].Margin; got != tc.wantMargin {
				t.Fatalf("margin = %d, want %d", got, tc.wantMargin)
			}
			if got := target.HasState(core.StateVulnerable); got != tc.wantState {
				t.Fatalf("target vulnerable = %v, want %v", got, tc.wantState)
			}
		})
	}
}

func TestRunEncounterRejectsInvalidDefenseProcedure(t *testing.T) {
	for _, defense := range []core.Procedure{core.ProcedureAttack, "unknown"} {
		t.Run(string(defense), func(t *testing.T) {
			result, target := runSingleAction(t, core.Vectors{R: 3}, core.Vectors{G: 1}, core.Action{
				PrimaryVector: core.VectorR, Procedure: core.ProcedureAttack, DefenseProcedure: defense,
			})
			if len(result.UndefinedSteps) != 1 || len(result.ActionResults) != 0 {
				t.Fatalf("expected one undefined step, got %v and %d results", result.UndefinedSteps, len(result.ActionResults))
			}
			if target.HasState(core.StateVulnerable) {
				t.Fatal("rejected action must not change the target")
			}
		})
	}
}

func TestRunEncounterRejectsNonRedAttack(t *testing.T) {
	result, target := runSingleAction(t, core.Vectors{R: 1, G: 5}, core.Vectors{G: 3}, core.Action{
		PrimaryVector: core.VectorG, Procedure: core.ProcedureAttack,
	})
	if len(result.UndefinedSteps) != 1 || len(result.ActionResults) != 0 || target.HasState(core.StateVulnerable) {
		t.Fatalf("attack using G must be unresolved and leave the target unchanged: %+v, %v", result, target.States)
	}
}

func runSingleAction(t *testing.T, actorVectors, targetVectors core.Vectors, action core.Action) (core.EncounterResult, *core.Character) {
	t.Helper()
	actor, err := core.NewCharacter("actor", "Actor", actorVectors, nil)
	if err != nil {
		t.Fatalf("building actor: %v", err)
	}
	target, err := core.NewCharacter("target", "Target", targetVectors, nil)
	if err != nil {
		t.Fatalf("building target: %v", err)
	}
	action.Actor, action.Target = "actor", "target"
	action.Intent, action.Consequence = "act", "consequence"
	action.TargetStateChange = core.StateVulnerable

	result, err := core.RunEncounter(
		map[string]*core.Character{"actor": &actor, "target": &target},
		core.Encounter{ID: "defense", Name: "Defense", Actions: []core.Action{action}},
	)
	if err != nil {
		t.Fatalf("RunEncounter failed: %v", err)
	}
	return result, &target
}

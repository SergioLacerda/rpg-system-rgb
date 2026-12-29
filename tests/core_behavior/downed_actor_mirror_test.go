package corebehavior

import (
	"strings"
	"testing"

	"github.com/SergioLacerda/rpg-system-rgb/internal/components/core"
)

// downedAction is an attack that always succeeds between the equal characters
// built by TestDownedActorFeatureExamples, so a resolved action is observable
// through the target state change.
func downedAction(actor, target string, change core.State) core.Action {
	return core.Action{
		Actor:             actor,
		Target:            target,
		PrimaryVector:     core.VectorR,
		Intent:            "attack",
		TargetStateChange: change,
		Procedure:         core.ProcedureAttack,
		Consequence:       "target is affected",
	}
}

func downByDamage(t *testing.T, character *core.Character) {
	t.Helper()
	if _, err := core.ApplyDamage(character, core.DamageInput{Impact: 100}); err != nil {
		t.Fatal(err)
	}
}

// mirrors: tests/features/encounters/downed_actor.feature#A character downed before the encounter cannot act
// mirrors: tests/features/encounters/downed_actor.feature#A character with no health cannot act without the downed state
// mirrors: tests/features/encounters/downed_actor.feature#A downed character cannot act on itself
// mirrors: tests/features/encounters/downed_actor.feature#A character downed by an earlier action loses later actions
// mirrors: tests/features/encounters/downed_actor.feature#Later actions of standing characters still resolve
// mirrors: tests/features/encounters/downed_actor.feature#A downed character cannot complete the objective
// mirrors: tests/features/encounters/downed_actor.feature#An action resolved before the actor falls stands
// mirrors: tests/features/encounters/downed_actor.feature#An injured character still acts
// mirrors: tests/features/encounters/downed_actor.feature#A downed character can still be targeted
func TestDownedActorFeatureExamples(t *testing.T) {
	cases := []struct {
		name      string
		arrange   func(t *testing.T, a, b *core.Character)
		actions   []core.Action
		objective *core.Objective
		resolved  int
		blocked   int
		aAffected bool
		aGuarded  bool
		bAffected bool
	}{
		{
			name:    "downed before the encounter",
			arrange: func(t *testing.T, _, b *core.Character) { downByDamage(t, b) },
			actions: []core.Action{downedAction("b", "a", core.StateVulnerable)},
			blocked: 1,
		},
		{
			name:    "no health without downed state",
			arrange: func(_ *testing.T, _, b *core.Character) { b.Resources.CurrentHealth = 0 },
			actions: []core.Action{downedAction("b", "a", core.StateVulnerable)},
			blocked: 1,
		},
		{
			name:    "acting on itself",
			arrange: func(t *testing.T, _, b *core.Character) { downByDamage(t, b) },
			actions: []core.Action{downedAction("b", "b", core.StateGuarded)},
			blocked: 1,
		},
		{
			name: "downed by an earlier action",
			actions: []core.Action{
				downedAction("a", "b", core.StateDowned),
				downedAction("b", "a", core.StateVulnerable),
			},
			resolved: 1,
			blocked:  1,
		},
		{
			name:    "later standing actor",
			arrange: func(t *testing.T, _, b *core.Character) { downByDamage(t, b) },
			actions: []core.Action{
				downedAction("b", "a", core.StateVulnerable),
				downedAction("a", "a", core.StateGuarded),
			},
			resolved: 1,
			blocked:  1,
			aGuarded: true,
		},
		{
			name:    "objective only reachable by the downed actor",
			arrange: func(t *testing.T, _, b *core.Character) { downByDamage(t, b) },
			actions: []core.Action{downedAction("b", "a", core.StateVulnerable)},
			objective: &core.Objective{
				DeadlineRounds: 1,
				Target:         "a",
				RequiredState:  core.StateVulnerable,
				FailureReason:  "nobody left standing",
			},
			blocked: 1,
		},
		{
			name: "acted before falling",
			actions: []core.Action{
				downedAction("b", "a", core.StateVulnerable),
				downedAction("a", "b", core.StateDowned),
			},
			resolved:  2,
			aAffected: true,
		},
		{
			name: "injured actor",
			arrange: func(t *testing.T, _, b *core.Character) {
				b.Resources.CurrentHealth = 1
				if err := b.AddState(core.StateInjured); err != nil {
					t.Fatal(err)
				}
			},
			actions:   []core.Action{downedAction("b", "a", core.StateVulnerable)},
			resolved:  1,
			aAffected: true,
		},
		{
			name:      "downed target",
			arrange:   func(t *testing.T, _, b *core.Character) { downByDamage(t, b) },
			actions:   []core.Action{downedAction("a", "b", core.StateVulnerable)},
			resolved:  1,
			bAffected: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, err := core.NewCharacter("a", "A", core.Vectors{R: 5, G: 1, B: 1}, nil)
			if err != nil {
				t.Fatal(err)
			}
			b, err := core.NewCharacter("b", "B", core.Vectors{R: 5, G: 1, B: 1}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if tc.arrange != nil {
				tc.arrange(t, &a, &b)
			}

			result, err := core.RunEncounter(
				map[string]*core.Character{"a": &a, "b": &b},
				core.Encounter{ID: "downed", Name: "Downed", Actions: tc.actions, Objective: tc.objective},
			)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.ActionResults) != tc.resolved {
				t.Fatalf("action results got %d want %d", len(result.ActionResults), tc.resolved)
			}
			if len(result.UndefinedSteps) != tc.blocked {
				t.Fatalf("undefined steps got %d want %d: %v", len(result.UndefinedSteps), tc.blocked, result.UndefinedSteps)
			}
			for _, step := range result.UndefinedSteps {
				if !strings.Contains(step, "actor b is downed") {
					t.Fatalf("undefined step must identify the downed actor, got %q", step)
				}
			}
			if a.HasState(core.StateVulnerable) != tc.aAffected {
				t.Fatalf("a vulnerable got %v want %v", a.HasState(core.StateVulnerable), tc.aAffected)
			}
			if a.HasState(core.StateGuarded) != tc.aGuarded {
				t.Fatalf("a guarded got %v want %v", a.HasState(core.StateGuarded), tc.aGuarded)
			}
			if b.HasState(core.StateGuarded) || b.HasState(core.StateVulnerable) != tc.bAffected {
				t.Fatalf("unexpected states for b: %v (want vulnerable=%v and no guarded state)", b.States, tc.bAffected)
			}
			if tc.objective != nil && result.Objective.Succeeded {
				t.Fatal("objective must fail when only a downed actor could meet it")
			}
		})
	}
}

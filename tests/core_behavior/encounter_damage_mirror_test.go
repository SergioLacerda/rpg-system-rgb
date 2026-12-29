package corebehavior

import (
	"math"
	"strings"
	"testing"

	"github.com/SergioLacerda/rpg-system-rgb/internal/components/core"
)

func rifle() *core.ActionDamage {
	return &core.ActionDamage{Source: core.ImpactSourceFirearm, WeaponValue: 6, Penetration: 2}
}

func shot(damage *core.ActionDamage, change core.State) core.Action {
	return core.Action{
		Actor:             "attacker",
		Target:            "target",
		PrimaryVector:     core.VectorR,
		Intent:            "attack",
		TargetStateChange: change,
		Procedure:         core.ProcedureAttack,
		Consequence:       "target is affected",
		Damage:            damage,
	}
}

func damageCharacters(t *testing.T) (attacker, target *core.Character) {
	t.Helper()
	a, err := core.NewCharacter("attacker", "Attacker", core.Vectors{R: 3, G: 2, B: 1}, nil)
	if err != nil {
		t.Fatal(err)
	}
	b, err := core.NewCharacter("target", "Target", core.Vectors{R: 2, G: 3, B: 2}, nil)
	if err != nil {
		t.Fatal(err)
	}
	b.Resources.Armor = 2
	return &a, &b
}

func runDamageEncounter(t *testing.T, attacker, target *core.Character, objective *core.Objective, actions ...core.Action) core.EncounterResult {
	t.Helper()
	result, err := core.RunEncounter(
		map[string]*core.Character{"attacker": attacker, "target": target},
		core.Encounter{ID: "damage", Name: "Damage", Actions: actions, Objective: objective},
	)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

// mirrors: tests/features/encounters/encounter_damage.feature#A hit at margin zero damages the shield
// mirrors: tests/features/encounters/encounter_damage.feature#Damage accumulates across actions
// mirrors: tests/features/encounters/encounter_damage.feature#Lethal damage meets an objective that requires a downed target
// mirrors: tests/features/encounters/encounter_damage.feature#Melee impact adds the attacker R
// mirrors: tests/features/encounters/encounter_damage.feature#A miss changes nothing
// mirrors: tests/features/encounters/encounter_damage.feature#Fully mitigated damage changes no resource
// mirrors: tests/features/encounters/encounter_damage.feature#A hit can damage and change state
// mirrors: tests/features/encounters/encounter_damage.feature#A state change without damage
func TestEncounterDamageFeatureExamples(t *testing.T) {
	melee := &core.ActionDamage{Source: core.ImpactSourceMelee, WeaponValue: 3}
	cases := []struct {
		name    string
		arrange func(attacker, target *core.Character)
		actions []core.Action
		shield  int
		health  int
		states  []core.State
	}{
		{
			name:    "one hit at margin zero",
			actions: []core.Action{shot(rifle(), "")},
			shield:  0, health: 8,
			states: []core.State{core.StateHealthy},
		},
		{
			name:    "two hits",
			actions: []core.Action{shot(rifle(), ""), shot(rifle(), "")},
			shield:  0, health: 2,
			states: []core.State{core.StateInjured},
		},
		{
			name:    "melee adds attacker R",
			actions: []core.Action{shot(melee, "")},
			shield:  2, health: 8,
			states: []core.State{core.StateHealthy, core.StateShielded},
		},
		{
			name:    "miss",
			arrange: func(attacker, _ *core.Character) { attacker.Vectors.R = 2 },
			actions: []core.Action{shot(rifle(), core.StateSuppressed)},
			shield:  6, health: 8,
			states: []core.State{core.StateHealthy, core.StateShielded},
		},
		{
			name:    "fully mitigated",
			arrange: func(_, target *core.Character) { target.Resources.Armor = 8 },
			actions: []core.Action{shot(rifle(), core.StateSuppressed)},
			shield:  6, health: 8,
			states: []core.State{core.StateHealthy, core.StateShielded, core.StateSuppressed},
		},
		{
			name:    "damage and state",
			actions: []core.Action{shot(rifle(), core.StateSuppressed)},
			shield:  0, health: 8,
			states: []core.State{core.StateHealthy, core.StateSuppressed},
		},
		{
			name:    "state without damage",
			actions: []core.Action{shot(nil, core.StateSuppressed)},
			shield:  6, health: 8,
			states: []core.State{core.StateHealthy, core.StateShielded, core.StateSuppressed},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			attacker, target := damageCharacters(t)
			if tc.arrange != nil {
				tc.arrange(attacker, target)
			}
			result := runDamageEncounter(t, attacker, target, nil, tc.actions...)
			if len(result.UndefinedSteps) != 0 {
				t.Fatalf("undefined steps: %v", result.UndefinedSteps)
			}
			assertDurability(t, target, tc.shield, tc.health)
			assertStates(t, target, tc.states)
		})
	}

	t.Run("three hits meet the downed objective", func(t *testing.T) {
		attacker, target := damageCharacters(t)
		objective := &core.Objective{DeadlineRounds: 1, Target: "target", RequiredState: core.StateDowned, FailureReason: "target standing"}
		result := runDamageEncounter(t, attacker, target, objective, shot(rifle(), ""), shot(rifle(), ""), shot(rifle(), ""))
		assertDurability(t, target, 0, 0)
		if !target.HasState(core.StateDowned) || !result.Objective.Succeeded {
			t.Fatalf("downed objective not met: states=%v objective=%+v", target.States, result.Objective)
		}
	})
}

func assertDurability(t *testing.T, character *core.Character, shield, health int) {
	t.Helper()
	if character.Resources.CurrentShield != shield || character.Resources.CurrentHealth != health {
		t.Fatalf("shield/health got %d/%d want %d/%d",
			character.Resources.CurrentShield, character.Resources.CurrentHealth, shield, health)
	}
}

func assertStates(t *testing.T, character *core.Character, want []core.State) {
	t.Helper()
	if len(character.States) != len(want) {
		t.Fatalf("states got %v want %v", character.States, want)
	}
	for _, state := range want {
		if !character.HasState(state) {
			t.Fatalf("states got %v want %v", character.States, want)
		}
	}
}

// mirrors: tests/features/encounters/encounter_damage.feature#A downed target cannot act afterwards
func TestEncounterDamageDownedTargetCannotAct(t *testing.T) {
	attacker, target := damageCharacters(t)
	reply := shot(nil, core.StateSuppressed)
	reply.Actor, reply.Target = "target", "attacker"

	result := runDamageEncounter(t, attacker, target, nil, shot(rifle(), ""), shot(rifle(), ""), shot(rifle(), ""), reply)

	assertDurability(t, target, 0, 0)
	if len(result.ActionResults) != 3 || attacker.HasState(core.StateSuppressed) {
		t.Fatalf("downed target must not act: results=%d states=%v", len(result.ActionResults), attacker.States)
	}
	if len(result.UndefinedSteps) != 1 || !strings.Contains(result.UndefinedSteps[0], "actor target is downed") {
		t.Fatalf("unexpected undefined steps: %v", result.UndefinedSteps)
	}
}

func TestEncounterDamageRejectsImpactOverflow(t *testing.T) {
	attacker, target := damageCharacters(t)
	damage := &core.ActionDamage{Source: core.ImpactSourceMelee, WeaponValue: math.MaxInt}
	result := runDamageEncounter(t, attacker, target, nil, shot(damage, core.StateSuppressed))
	if len(result.ActionResults) != 0 || len(result.UndefinedSteps) != 1 ||
		!strings.Contains(result.UndefinedSteps[0], "melee impact") {
		t.Fatalf("overflowing impact should leave the action unresolved: %+v", result)
	}
	assertDurability(t, target, 6, 8)
	assertStates(t, target, []core.State{core.StateHealthy, core.StateShielded})
}

// mirrors: tests/features/encounters/encounter_damage.feature#A damage-owned state conflicts with declared damage
// mirrors: tests/features/encounters/encounter_damage.feature#Invalid damage values are rejected
func TestEncounterDamageRejectsInvalidDeclarations(t *testing.T) {
	invalid := func(mutate func(*core.ActionDamage)) core.Action {
		damage := rifle()
		mutate(damage)
		return shot(damage, "")
	}
	cases := map[string]core.Action{
		"healthy conflict":     shot(rifle(), core.StateHealthy),
		"injured conflict":     shot(rifle(), core.StateInjured),
		"downed conflict":      shot(rifle(), core.StateDowned),
		"shielded conflict":    shot(rifle(), core.StateShielded),
		"unknown source":       invalid(func(d *core.ActionDamage) { d.Source = "psychic" }),
		"negative weapon":      invalid(func(d *core.ActionDamage) { d.WeaponValue = -1 }),
		"negative penetration": invalid(func(d *core.ActionDamage) { d.Penetration = -1 }),
	}

	for name, action := range cases {
		t.Run(name, func(t *testing.T) {
			attacker, target := damageCharacters(t)
			result := runDamageEncounter(t, attacker, target, nil, action)
			if len(result.UndefinedSteps) != 1 || len(result.ActionResults) != 0 {
				t.Fatalf("want one undefined step and no result, got %v / %d", result.UndefinedSteps, len(result.ActionResults))
			}
			assertDurability(t, target, 6, 8)
			assertStates(t, target, []core.State{core.StateHealthy, core.StateShielded})
		})
	}
}

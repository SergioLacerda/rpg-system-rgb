package core_test

import (
	"reflect"
	"testing"

	"github.com/SergioLacerda/rpg-system-rgb/internal/components/core"
	"github.com/SergioLacerda/rpg-system-rgb/internal/components/core/fixtures"
)

func TestRunEncounterReportsOneStepPerActionInDeclaredOrder(t *testing.T) {
	strike := fixtures.Encounters()[0].Actions[0]
	ghost := strike
	ghost.Actor = "ghost"
	invalid := strike
	invalid.Intent = ""
	invalid.Round = 3
	reposition := strike
	reposition.Procedure = core.ProcedureReposition
	reposition.DefenseProcedure = ""
	reposition.Round = 2

	result, err := core.RunEncounter(fixtures.Characters(), core.Encounter{
		ID:      "steps",
		Name:    "Steps",
		Actions: []core.Action{ghost, strike, invalid, reposition},
	})
	if err != nil {
		t.Fatalf("RunEncounter returned error: %v", err)
	}

	first, second := core.Resolve(5, 0, 5), core.Resolve(5, 0, 5)
	want := []core.EncounterStep{
		{Round: 1, DefenseProcedure: core.ProcedureEvade, Error: "missing actor ghost"},
		{Round: 1, DefenseProcedure: core.ProcedureEvade, Resolution: &first},
		{Round: 3, DefenseProcedure: core.ProcedureEvade, Error: "action intent must be non-empty"},
		{Round: 2, DefenseProcedure: core.ProcedureReposition, Resolution: &second},
	}
	if !reflect.DeepEqual(result.Steps, want) {
		t.Fatalf("Steps = %#v\nwant %#v", result.Steps, want)
	}
	if !reflect.DeepEqual(result.ActionResults, []core.Resolution{first, second}) {
		t.Fatalf("ActionResults changed: %#v", result.ActionResults)
	}
	wantUndefined := []string{"missing actor ghost", "action intent must be non-empty"}
	if !reflect.DeepEqual(result.UndefinedSteps, wantUndefined) {
		t.Fatalf("UndefinedSteps changed: %#v", result.UndefinedSteps)
	}
}

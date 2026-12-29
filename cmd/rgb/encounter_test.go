package main

import "testing"

func TestRunEncounterRunExecutesVersionedExample(t *testing.T) {
	err := run([]string{"encounter", "run", "--file", "../../docs/examples/encounters/attack-defense-loop.json"})
	if err != nil {
		t.Fatalf("encounter run returned error: %v", err)
	}
}

func TestRunEncounterRunSurfacesReadErrors(t *testing.T) {
	if err := run([]string{"encounter", "run", "--file", t.TempDir() + "/absent.json"}); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestRunEncounterRunAcceptsJSONFormat(t *testing.T) {
	err := run([]string{"encounter", "run", "--file", "../../docs/examples/encounters/attack-defense-loop.json", "--format", "json"})
	if err != nil {
		t.Fatalf("encounter run returned error: %v", err)
	}
}

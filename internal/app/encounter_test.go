package app

import (
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const exampleEncounter = "../../docs/examples/encounters/attack-defense-loop.json"

const exampleText = `Encounter: Attack And Defense Loop (attack-defense-loop)

Actions
1. [round 1] red-vanguard -> green-runner (R, attack vs evade): 5 vs 5, margin 0, success_with_cost
2. [round 2] red-vanguard -> green-runner (R, attack vs evade): 5 vs 5, margin 0, success_with_cost

Final state
- green-runner: health 8/8, shield 2/6, states: healthy, shielded, vulnerable
- red-vanguard: health 11/11, shield 6/6, states: healthy, shielded

Objective: succeeded in round 1
`

func TestRunEncounterFileRendersVersionedExample(t *testing.T) {
	for range 5 {
		got, err := RunEncounterFile(exampleEncounter, "text")
		if err != nil {
			t.Fatalf("RunEncounterFile returned error: %v", err)
		}
		if got != exampleText {
			t.Fatalf("output =\n%s\nwant\n%s", got, exampleText)
		}
	}
}

// encounterJSON builds a two-character encounter file body.
func encounterJSON(actions, extra string) string {
	return `{"schema":"rgb-encounter/0.1","characters":[
		{"id":"a","name":"A","vectors":{"R":5,"G":2,"B":2}},
		{"id":"b","name":"B","vectors":{"R":2,"G":2,"B":2}}],
		"encounter":{"id":"e","name":"E","actions":[` + actions + `]` + extra + `}}`
}

const strike = `{"actor":"a","target":"b","primary_vector":"R","procedure":"attack","intent":"i","consequence":"c"}`

func writeEncounter(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "encounter.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunEncounterFileText(t *testing.T) {
	ghost := strings.Replace(strike, `"actor":"a"`, `"actor":"ghost"`, 1)
	lethal := strings.Replace(strike, `"intent"`, `"damage":{"source":"melee","weapon_value":20},"intent"`, 1)
	reply := strings.Replace(strike, `"actor":"a","target":"b"`, `"actor":"b","target":"a"`, 1)
	objective := `,"objective":{"deadline_rounds":3,"target":"b","required_state":"covered","failure_reason":"target escaped"}`
	cases := map[string]struct {
		body string
		want []string
	}{
		"unresolved step keeps the others and no objective": {
			encounterJSON(ghost+","+strike+","+strike, ""),
			[]string{
				"1. [round 1] ghost -> b: unresolved: missing actor ghost\n2. [round 1] a -> b",
				"\n3. [round 1] a -> b (R, attack vs evade): 5 vs 2, margin 3, strong_success\n",
				"Objective: none\n",
			},
		},
		"failed objective": {
			encounterJSON(strike, objective),
			[]string{"Objective: failed in round 3: target escaped\n"},
		},
		"downed actor": {
			encounterJSON(lethal+","+reply, ""),
			[]string{
				"2. [round 1] b -> a: unresolved: actor b is downed and cannot act\n",
				"- b: health 0/8, shield 0/6, states: downed\n",
			},
		},
		"armor is mitigated by penetration": {
			strings.Replace(
				encounterJSON(strings.Replace(strike, `"intent"`, `"damage":{"source":"firearm","weapon_value":9,"penetration":1},"intent"`, 1), ""),
				`"id":"b",`, `"id":"b","armor":4,`, 1),
			[]string{"- b: health 8/8, shield 0/6, armor 4, states: healthy\n"},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := RunEncounterFile(writeEncounter(t, tc.body), "text")
			if err != nil {
				t.Fatalf("RunEncounterFile returned error: %v", err)
			}
			for _, want := range tc.want {
				if !strings.Contains(got, want) {
					t.Fatalf("output =\n%s\nmissing %q", got, want)
				}
			}
		})
	}
}

func TestRunEncounterFileRejectsBadInput(t *testing.T) {
	valid := encounterJSON(strike, "")
	edit := func(old, replacement string) string { return strings.Replace(valid, old, replacement, 1) }
	cases := map[string]struct{ body, want string }{
		"malformed":         {"{", `invalid encounter JSON "`},
		"trailing content":  {valid + "{}", "unexpected content after the encounter object"},
		"unknown field":     {edit(`"intent"`, `"roud":3,"intent"`), `unknown field "roud"`},
		"missing schema":    {edit(`"schema":"rgb-encounter/0.1",`, ""), `unsupported schema ""`},
		"unknown schema":    {edit("encounter/0.1", "encounter/9"), `unsupported schema "rgb-encounter/9"`},
		"no characters":     {`{"schema":"rgb-encounter/0.1","characters":[]}`, "characters must be non-empty"},
		"duplicate id":      {edit(`"id":"b"`, `"id":"a"`), `duplicate character id "a"`},
		"missing vector":    {edit(`,"B":2}`, "}"), `character "a" must declare vectors R, G and B`},
		"negative vector":   {edit(`"R":5`, `"R":-1`), "vectors must be non-negative"},
		"health overflow":   {edit(`"R":5`, `"R":`+strconv.Itoa(math.MaxInt)), "derived health"},
		"shield overflow":   {edit(`"B":2`, `"B":`+strconv.Itoa(math.MaxInt/3+1)), "derived shield"},
		"negative armor":    {edit(`"id":"a",`, `"id":"a","armor":-1,`), `character "a" armor must be non-negative`},
		"empty name":        {edit(`"name":"A"`, `"name":""`), "character name must be non-empty"},
		"no encounter":      {edit(`"id":"e"`, `"id":""`), "encounter ID must be non-empty"},
		"invalid objective": {encounterJSON(strike, `,"objective":{}`), "encounter objective invalid"},
		"unknown objective target": {
			encounterJSON(strike, `,"objective":{"deadline_rounds":1,"target":"ghost","required_state":"covered","failure_reason":"f"}`),
			`objective target "ghost" is not a declared character`,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := RunEncounterFile(writeEncounter(t, tc.body), "text")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want it to contain %q", err, tc.want)
			}
			if got != "" {
				t.Fatalf("expected no output on error, got %q", got)
			}
		})
	}
}

func TestRunEncounterFileRejectsMissingFile(t *testing.T) {
	if _, err := RunEncounterFile(filepath.Join(t.TempDir(), "absent.json"), "text"); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestRunEncounterFileJSON(t *testing.T) {
	ghost := strings.Replace(strike, `"actor":"a"`, `"actor":"ghost"`, 1)
	body := encounterJSON(ghost+","+strike,
		`,"objective":{"deadline_rounds":3,"target":"b","required_state":"healthy","failure_reason":"f"}`)
	want := `{
  "schema": "rgb-encounter-result/0.1",
  "encounter_id": "e",
  "steps": [
    {
      "index": 1,
      "round": 1,
      "actor": "ghost",
      "target": "b",
      "status": "unresolved",
      "error": "missing actor ghost"
    },
    {
      "index": 2,
      "round": 1,
      "actor": "a",
      "target": "b",
      "status": "resolved",
      "resolution": {
        "acting_value": 5,
        "modifier": 0,
        "opposing_value": 2,
        "margin": 3,
        "outcome": "strong_success"
      }
    }
  ],
  "characters": [
    {
      "id": "a",
      "health": {
        "current": 11,
        "max": 11
      },
      "shield": {
        "current": 6,
        "max": 6
      },
      "armor": 0,
      "states": [
        "healthy",
        "shielded"
      ]
    },
    {
      "id": "b",
      "health": {
        "current": 8,
        "max": 8
      },
      "shield": {
        "current": 6,
        "max": 6
      },
      "armor": 0,
      "states": [
        "healthy",
        "shielded"
      ]
    }
  ],
  "objective": {
    "succeeded": true,
    "resolved_round": 1
  }
}
`
	for range 5 {
		got, err := RunEncounterFile(writeEncounter(t, body), "json")
		if err != nil {
			t.Fatalf("RunEncounterFile returned error: %v", err)
		}
		if got != want {
			t.Fatalf("output =\n%s\nwant\n%s", got, want)
		}
	}
}

func TestRunEncounterFileJSONObjective(t *testing.T) {
	failed, err := RunEncounterFile(writeEncounter(t, encounterJSON(strike,
		`,"objective":{"deadline_rounds":2,"target":"b","required_state":"covered","failure_reason":"target escaped"}`)), "json")
	if err != nil {
		t.Fatalf("RunEncounterFile returned error: %v", err)
	}
	want := `"objective": {
    "succeeded": false,
    "resolved_round": 2,
    "failure_reason": "target escaped"
  }`
	if !strings.Contains(failed, want) {
		t.Fatalf("output =\n%s\nmissing %s", failed, want)
	}
	none, err := RunEncounterFile(writeEncounter(t, encounterJSON(strike, "")), "json")
	if err != nil {
		t.Fatalf("RunEncounterFile returned error: %v", err)
	}
	if strings.Contains(none, `"objective"`) {
		t.Fatalf("expected no objective key, got\n%s", none)
	}
}

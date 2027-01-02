package core

import "fmt"

// Encounter is a scripted sequence of actions, optionally bound to a
// round-deadline Objective. An encounter can succeed through its objective
// without requiring every opposing character to be defeated.
type Encounter struct {
	ID      string
	Name    string
	Actions []Action
	// Objective declares the round-bound success condition for this
	// encounter. Nil means the encounter has no round-deadline objective.
	Objective *Objective
}

// Objective declares a round-deadline success condition for an encounter:
// a target character must obtain a required state before the deadline round
// ends, or the encounter fails for the declared reason. A state the target
// already holds counts, and losing it afterwards does not undo the success.
type Objective struct {
	DeadlineRounds int
	Target         string
	RequiredState  State
	FailureReason  string
}

// Validate reports whether the objective is well-formed.
func (objective Objective) Validate() error {
	if objective.DeadlineRounds < 1 {
		return fmt.Errorf("objective deadline rounds must be at least 1")
	}
	if objective.Target == "" {
		return fmt.Errorf("objective target must be non-empty")
	}
	if !validState(objective.RequiredState) {
		return fmt.Errorf("unknown objective required state %q", objective.RequiredState)
	}
	if objective.FailureReason == "" {
		return fmt.Errorf("objective failure reason must be non-empty")
	}
	return nil
}

// ObjectiveOutcome reports whether a declared Objective was met before its
// round deadline. On success ResolvedRound is the round in which the required
// state was first observed; on failure it is the later of the deadline and
// the last round reached.
type ObjectiveOutcome struct {
	Declared      bool
	Succeeded     bool
	ResolvedRound int
	FailureReason string
}

// EncounterStep reports what happened to one declared action.
type EncounterStep struct {
	// Round is the action's round, with an unspecified round read as 1.
	Round int
	// DefenseProcedure is the procedure the target opposes with.
	DefenseProcedure Procedure
	// Resolution is nil when the action was not resolved.
	Resolution *Resolution
	// Error explains why the step could not be resolved.
	Error string
}

// EncounterResult is the outcome of running an Encounter: each action's
// resolution, any steps that could not be resolved, and the objective
// outcome when one was declared. Steps has one item per action, in declared
// order, so each resolution or error can be matched to its action.
type EncounterResult struct {
	ActionResults  []Resolution
	UndefinedSteps []string
	Steps          []EncounterStep
	Objective      ObjectiveOutcome
}

// RunEncounter resolves every action in the encounter against the supplied
// characters, in list order, and evaluates the encounter's Objective, when
// one is declared, before the first action and after each one until it
// succeeds. The round clock is the highest round reached so far and never
// goes back; every action is still resolved after a success or past the
// deadline. A downed actor's action
// is not resolved and is reported in UndefinedSteps. An encounter can
// succeed through its objective without defeating every opposing
// character.
func RunEncounter(characters map[string]*Character, encounter Encounter) (EncounterResult, error) {
	if err := validateEncounterShape(encounter); err != nil {
		return EncounterResult{}, err
	}

	result := EncounterResult{}
	currentRound := 0
	trackObjective(characters, encounter.Objective, currentRound, &result)
	for _, action := range encounter.Actions {
		round := runStep(characters, action, &result)
		if round > currentRound {
			currentRound = round
		}
		trackObjective(characters, encounter.Objective, currentRound, &result)
	}

	return result, nil
}

// runStep resolves one action, records its step in result, and returns the
// round that advances the encounter clock.
func runStep(characters map[string]*Character, action Action, result *EncounterResult) int {
	step := EncounterStep{Round: max(action.Round, 1), DefenseProcedure: action.opposingProcedure()}
	if action.Round < 0 {
		step.Round = action.Round
	}
	resolved := len(result.ActionResults)
	round, err := resolveAction(characters, action, result)
	if len(result.ActionResults) > resolved {
		resolution := result.ActionResults[resolved]
		step.Resolution = &resolution
	}
	if err != nil {
		step.Error = err.Error()
		result.UndefinedSteps = append(result.UndefinedSteps, step.Error)
	}
	result.Steps = append(result.Steps, step)
	return round
}

// validateEncounterShape reports whether the encounter's own fields
// (independent of any specific character map) are well-formed: ID, name,
// a non-empty action list, and the objective when one is declared.
func validateEncounterShape(encounter Encounter) error {
	if encounter.ID == "" {
		return fmt.Errorf("encounter ID must be non-empty")
	}
	if encounter.Name == "" {
		return fmt.Errorf("encounter name must be non-empty")
	}
	if len(encounter.Actions) == 0 {
		return fmt.Errorf("encounter actions must be non-empty")
	}
	if encounter.Objective != nil {
		if err := encounter.Objective.Validate(); err != nil {
			return fmt.Errorf("encounter objective invalid: %w", err)
		}
	}
	return nil
}

// resolveAction validates and resolves a single action against characters,
// appending its Resolution to result and applying its damage and target
// state change on a hit. It returns the action's effective round, or an error
// describing why the step could not be resolved.
func resolveAction(characters map[string]*Character, action Action, result *EncounterResult) (int, error) {
	if err := action.Validate(); err != nil {
		return 0, err
	}
	round := action.Round
	if round == 0 {
		round = 1
	}

	actingValue, opposingValue, err := resolveActionValues(characters, action)
	if err != nil {
		return round, err
	}

	resolution := Resolve(actingValue, 0, opposingValue)
	if resolution.Outcome.Successful() {
		if err := applyHit(characters[action.Actor], characters[action.Target], action); err != nil {
			return round, err
		}
	}
	result.ActionResults = append(result.ActionResults, resolution)
	return round, nil
}

// applyHit applies a successful action to its target: the declared damage
// first, then the declared state change.
func applyHit(actor, target *Character, action Action) error {
	if action.Damage != nil {
		impact, err := ComputeImpact(action.Damage.Source, action.Damage.WeaponValue, actor.Vectors.R)
		if err != nil {
			return err
		}
		if _, err := ApplyDamage(target, DamageInput{Impact: impact, Penetration: action.Damage.Penetration}); err != nil {
			return err
		}
	}
	if action.TargetStateChange != "" {
		_ = target.AddState(action.TargetStateChange) //nolint:errcheck // best-effort state tag from action
	}
	return nil
}

// resolveActionValues looks up the action's actor and target and computes
// the acting/opposing vector values used to resolve the action, without
// mutating any character state.
func resolveActionValues(characters map[string]*Character, action Action) (actingValue, opposingValue int, err error) {
	actor := characters[action.Actor]
	if actor == nil {
		return 0, 0, fmt.Errorf("missing actor %s", action.Actor)
	}
	// State and health can diverge, so either one marks the actor as downed.
	if actor.HasState(StateDowned) || actor.Resources.IsDown() {
		return 0, 0, fmt.Errorf("actor %s is downed and cannot act", action.Actor)
	}
	target := characters[action.Target]
	if target == nil {
		return 0, 0, fmt.Errorf("missing target %s", action.Target)
	}

	actingValue, err = actor.Vectors.Value(action.PrimaryVector)
	if err != nil {
		return 0, 0, err
	}
	opposingValue, err = DefenseValue(*target, action.opposingProcedure())
	if err != nil {
		return 0, 0, err
	}
	return actingValue, opposingValue, nil
}

// trackObjective updates the objective outcome for the current round, keeping
// the first success.
func trackObjective(characters map[string]*Character, objective *Objective, currentRound int, result *EncounterResult) {
	if objective == nil || result.Objective.Succeeded {
		return
	}
	result.Objective = evaluateObjective(characters, *objective, currentRound)
}

// evaluateObjective reports success when the objective's target holds the
// required state and the round clock has not passed the deadline, and failure
// otherwise.
func evaluateObjective(characters map[string]*Character, objective Objective, currentRound int) ObjectiveOutcome {
	outcome := ObjectiveOutcome{Declared: true, FailureReason: objective.FailureReason}
	target := characters[objective.Target]
	if target != nil && target.HasState(objective.RequiredState) && currentRound <= objective.DeadlineRounds {
		outcome.Succeeded = true
		outcome.ResolvedRound = currentRound
		if outcome.ResolvedRound == 0 {
			outcome.ResolvedRound = 1
		}
		return outcome
	}
	outcome.ResolvedRound = max(currentRound, objective.DeadlineRounds)
	return outcome
}

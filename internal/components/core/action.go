package core

import "fmt"

// Action is one declared step of an encounter: an actor applying a vector
// against a target through a named procedure, with its intended state
// change and narrative consequence.
type Action struct {
	Actor             string
	Target            string
	PrimaryVector     Vector
	SecondaryVector   Vector
	Intent            string
	TargetStateChange State
	// Procedure is the technique the actor uses.
	Procedure Procedure
	// DefenseProcedure is the technique the target opposes with. Empty means
	// evade against an attack, and Procedure for any other action.
	DefenseProcedure Procedure
	Consequence      string
	// Round is the 1-indexed encounter round this action occurs in. Zero
	// means unspecified and is treated as round 1.
	Round int
}

// Validate reports whether the action satisfies the minimal action
// classification contract: actor, target, vectors, intent, state change,
// procedure, and consequence must all be well-formed.
func (action Action) Validate() error {
	if err := action.validateParticipants(); err != nil {
		return err
	}
	return action.validateNarrative()
}

func (action Action) validateParticipants() error {
	if action.Round < 0 {
		return fmt.Errorf("action round must be non-negative")
	}
	if action.Actor == "" {
		return fmt.Errorf("action actor must be non-empty")
	}
	if action.Target == "" {
		return fmt.Errorf("action target must be non-empty")
	}
	if err := action.PrimaryVector.Validate(); err != nil {
		return fmt.Errorf("primary vector invalid: %w", err)
	}
	if action.SecondaryVector != "" {
		if err := action.SecondaryVector.Validate(); err != nil {
			return fmt.Errorf("secondary vector invalid: %w", err)
		}
	}
	return nil
}

func (action Action) validateNarrative() error {
	if action.Intent == "" {
		return fmt.Errorf("action intent must be non-empty")
	}
	if action.TargetStateChange != "" && !validState(action.TargetStateChange) {
		return fmt.Errorf("unknown target state change %q", action.TargetStateChange)
	}
	if err := action.validateProcedures(); err != nil {
		return err
	}
	if action.Consequence == "" {
		return fmt.Errorf("action consequence must be non-empty")
	}
	return nil
}

func (action Action) validateProcedures() error {
	if err := action.Procedure.Validate(); err != nil {
		return err
	}
	if action.Procedure == ProcedureAttack && action.PrimaryVector != VectorR {
		return fmt.Errorf("attack procedure requires primary vector %s", VectorR)
	}
	if action.DefenseProcedure == "" {
		return nil
	}
	if action.DefenseProcedure == ProcedureAttack {
		return fmt.Errorf("defense procedure cannot be %q", ProcedureAttack)
	}
	if err := action.DefenseProcedure.Validate(); err != nil {
		return fmt.Errorf("defense procedure invalid: %w", err)
	}
	return nil
}

// opposingProcedure returns the procedure the target opposes the action with.
func (action Action) opposingProcedure() Procedure {
	switch {
	case action.DefenseProcedure != "":
		return action.DefenseProcedure
	case action.Procedure == ProcedureAttack:
		return ProcedureEvade
	default:
		return action.Procedure
	}
}

Feature: Downed characters cannot act
  A character with no health remaining, or holding the downed state, cannot act,
  per docs/core/en/combat/damage_model.md.

  Rule: A downed actor's action is not resolved

    Scenario: A character downed before the encounter cannot act
      Given a character "b" downed by incoming damage
      When "b" attempts to act against "a"
      Then the action must not be resolved
      And "a" must remain unchanged
      And one undefined step must report that "b" is downed

    Scenario: A character with no health cannot act without the downed state
      Given a character "b" with health 0 and no downed state
      When "b" attempts to act against "a"
      Then the action must not be resolved
      And one undefined step must report that "b" is downed

    Scenario: A downed character cannot act on itself
      Given a downed character "b"
      When "b" attempts to act on itself
      Then the action must not be resolved

    Scenario: A character downed by an earlier action loses later actions
      Given "a" downs "b" during the encounter
      When "b" attempts to act afterwards in the same round
      Then only the action of "a" must be resolved
      And one undefined step must report that "b" is downed

    Scenario: Later actions of standing characters still resolve
      Given a downed character "b"
      When "b" attempts to act before "a"
      Then the action of "a" must be resolved

    Scenario: A downed character cannot complete the objective
      Given only a downed character could meet the objective
      When the downed character attempts to act
      Then the encounter objective must fail

  Rule: Standing characters act normally

    Scenario: An action resolved before the actor falls stands
      Given "b" acts before "a" downs "b"
      When the encounter runs
      Then both actions must be resolved

    Scenario: An injured character still acts
      Given an injured character "b" with health above 0
      When "b" attempts to act against "a"
      Then the action must be resolved

    Scenario: A downed character can still be targeted
      Given a downed character "b"
      When "a" attempts to act against "b"
      Then the action must be resolved

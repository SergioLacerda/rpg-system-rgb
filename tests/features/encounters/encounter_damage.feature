Feature: Encounter attacks apply damage
  A hit with declared damage runs the damage pipeline against the target,
  per docs/core/en/combat/damage_model.md and attack_and_defense.md.

  Background:
    Given an attacker with R 3, G 2 and B 1
    And a target with R 2, G 3, B 2, health 8, shield 6 and armor 2
    And a rifle with impact 6 and penetration 2

  Rule: A hit runs the damage pipeline

    Scenario: A hit at margin zero damages the shield
      When the attacker hits the target once with the rifle
      Then the target shield must be 0
      And the target health must be 8
      And the target must lose the shielded state

    Scenario: Damage accumulates across actions
      When the attacker hits the target twice with the rifle
      Then the target health must be 2
      And the target must be injured

    Scenario: Lethal damage meets an objective that requires a downed target
      When the attacker hits the target three times with the rifle
      Then the target health must be 0
      And the target must be downed
      And the encounter objective must succeed

    Scenario: Melee impact adds the attacker R
      When the attacker hits the target with a weapon of value 3 in melee
      Then the target shield must be 2
      And the target health must be 8

    Scenario: A miss changes nothing
      Given the attacker has R 2
      When the attacker misses the target with the rifle and a suppressed state
      Then the target shield must be 6
      And the target health must be 8
      And the target must gain no state

    Scenario: Fully mitigated damage changes no resource
      Given the target has armor 8
      When the attacker hits the target once with the rifle and a suppressed state
      Then the target shield must be 6
      And the target health must be 8
      And the target must be suppressed

    Scenario: A hit can damage and change state
      When the attacker hits the target once with the rifle and a suppressed state
      Then the target shield must be 0
      And the target must be suppressed

    Scenario: A downed target cannot act afterwards
      When the attacker downs the target and the target then attacks
      Then the action of the target must not be resolved
      And one undefined step must report that the target is downed

  Rule: An action without damage keeps its declared state change

    Scenario: A state change without damage
      When the attacker hits the target with only a suppressed state
      Then the target shield must be 6
      And the target health must be 8
      And the target must be suppressed

  Rule: Invalid damage is not resolved

    Scenario: A damage-owned state conflicts with declared damage
      When the attacker declares damage and a state owned by the damage pipeline
      Then the target must remain unchanged
      And one undefined step must be reported

    Scenario: Invalid damage values are rejected
      When the attacker declares an unknown source or a negative value
      Then the target must remain unchanged
      And one undefined step must be reported

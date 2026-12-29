# Changelog

## 0.1.0 (2026-12-29)

The first release of katanuki, a CLI that keeps Japanese wording consistent.

### Features

* Find and fix wording by rules, conjugated forms included: the rule `確認する: 確かめる` also turns 確認すれば into 確かめれば
* Fix only what is safe, and show the rest as suggestions or questions
* Define rules by ID in `katanuki.yaml`, on top of a standard set, with completion in editors from a JSON Schema
* Check only the lines you changed with `--changed`, and get JSON with `--json`
* Teach coding agents the rules with `katanuki --skill`, also available as a Claude Code plugin

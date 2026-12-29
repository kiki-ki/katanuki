# Changelog

## [0.2.0](https://github.com/kiki-ki/katanuki/compare/v0.1.0...v0.2.0) (2026-12-29)


### ⚠ BREAKING CHANGES

* print messages in English and give errors a structure ([#19](https://github.com/kiki-ki/katanuki/issues/19))

### Features

* check sentence length, tone and double negatives ([#6](https://github.com/kiki-ki/katanuki/issues/6)) ([@kiki-ki](https://github.com/kiki-ki)) ([d458f9d](https://github.com/kiki-ki/katanuki/commit/d458f9de3344919f93c15f01629cef137e0add07))
* print messages in English and give errors a structure ([#19](https://github.com/kiki-ki/katanuki/issues/19)) ([@kiki-ki](https://github.com/kiki-ki)) ([8eca96f](https://github.com/kiki-ki/katanuki/commit/8eca96fce712cb4335fb087f29d476e746ff3c74))

## 0.1.0 (2026-12-29)

The first release of katanuki, a CLI that keeps Japanese wording consistent.

### Features

* Find and fix wording by rules, conjugated forms included: the rule `確認する: 確かめる` also turns 確認すれば into 確かめれば
* Fix only what is safe, and show the rest as suggestions or questions
* Define rules by ID in `katanuki.yaml`, on top of a standard set, with completion in editors from a JSON Schema
* Check only the lines you changed with `--changed`, and get JSON with `--json`
* Teach coding agents the rules with `katanuki --skill`, also available as a Claude Code plugin

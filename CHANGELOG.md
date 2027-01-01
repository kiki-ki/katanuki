# Changelog

## [0.12.0](https://github.com/kiki-ki/katanuki/compare/v0.11.0...v0.12.0) (2027-01-01)


### ⚠ BREAKING CHANGES

* **cli:** make the commands and their output consistent ([#108](https://github.com/kiki-ki/katanuki/issues/108))

### Features

* **cli:** make the commands and their output consistent ([#108](https://github.com/kiki-ki/katanuki/issues/108)) ([@kiki-ki](https://github.com/kiki-ki)) ([7b33ea2](https://github.com/kiki-ki/katanuki/commit/7b33ea2d81b706a03d158adc829e17785fcf6108))
* **presets:** add six frequent spelling rules to the standard rules ([#106](https://github.com/kiki-ki/katanuki/issues/106)) ([@kiki-ki](https://github.com/kiki-ki)) ([d2c3a50](https://github.com/kiki-ki/katanuki/commit/d2c3a50d426ed8ca6b629c9779d7ec4eb551bae5))

## [0.11.0](https://github.com/kiki-ki/katanuki/compare/v0.10.0...v0.11.0) (2026-12-31)


### Features

* **style:** replace half-width kana and punctuation ([#101](https://github.com/kiki-ki/katanuki/issues/101)) ([@kiki-ki](https://github.com/kiki-ki)) ([1d8cd10](https://github.com/kiki-ki/katanuki/commit/1d8cd1026d96020322d7981aed93469b81757c65))
* **style:** suggest the correct form for ら抜き verbs ([#104](https://github.com/kiki-ki/katanuki/issues/104)) ([@kiki-ki](https://github.com/kiki-ki)) ([16a7dbc](https://github.com/kiki-ki/katanuki/commit/16a7dbcf84d0a8da389134f568eaa50bf976af04))


### Bug Fixes

* **action:** stop on Windows runners with a clear message ([#102](https://github.com/kiki-ki/katanuki/issues/102)) ([@kiki-ki](https://github.com/kiki-ki)) ([83d0296](https://github.com/kiki-ki/katanuki/commit/83d02966ca6da562cf23c159f3a0c136a3212ae6))

## [0.10.0](https://github.com/kiki-ki/katanuki/compare/v0.9.0...v0.10.0) (2026-12-31)


### Features

* **presets:** raise the standard sentence length limit to 80 ([#99](https://github.com/kiki-ki/katanuki/issues/99)) ([@kiki-ki](https://github.com/kiki-ki)) ([990beea](https://github.com/kiki-ki/katanuki/commit/990beea1eb41945d272c066f60195c80ad53361a))


### Bug Fixes

* **engine:** only suggest when a bracket or a list comes before the noun ([#96](https://github.com/kiki-ki/katanuki/issues/96)) ([@kiki-ki](https://github.com/kiki-ki)) ([3d8056b](https://github.com/kiki-ki/katanuki/commit/3d8056be562646c8a66448d15a83f1c163b9ccb4))

## [0.9.0](https://github.com/kiki-ki/katanuki/compare/v0.8.0...v0.9.0) (2026-12-31)


### Features

* **cli:** show each fix, and end with one summary line ([#88](https://github.com/kiki-ki/katanuki/issues/88)) ([@kiki-ki](https://github.com/kiki-ki)) ([55bf49b](https://github.com/kiki-ki/katanuki/commit/55bf49b4adef811c0846eb4e1f300245f2a04167))

## [0.8.0](https://github.com/kiki-ki/katanuki/compare/v0.7.0...v0.8.0) (2026-12-31)


### Features

* **engine:** find the words of rules inside katakana compounds ([#83](https://github.com/kiki-ki/katanuki/issues/83)) ([@kiki-ki](https://github.com/kiki-ki)) ([cbd13cc](https://github.com/kiki-ki/katanuki/commit/cbd13cc892e3458d82bf8c67c8401d0e026992d1))
* **presets:** add more rules from the guideline to the standard rules ([#85](https://github.com/kiki-ki/katanuki/issues/85)) ([@kiki-ki](https://github.com/kiki-ki)) ([15eeafe](https://github.com/kiki-ki/katanuki/commit/15eeafe0b14e6544908f82f96d325257681c383d))
* **presets:** suggest する for させていただく ([#86](https://github.com/kiki-ki/katanuki/issues/86)) ([@kiki-ki](https://github.com/kiki-ki)) ([e9e5e32](https://github.com/kiki-ki/katanuki/commit/e9e5e32b6138250cd4b4a1f3a9bf20d3a747f36c))

## [0.7.0](https://github.com/kiki-ki/katanuki/compare/v0.6.0...v0.7.0) (2026-12-31)


### Features

* **engine:** tell auxiliary uses of 事, 下さる and 頂く from their kanji uses ([#79](https://github.com/kiki-ki/katanuki/issues/79)) ([@kiki-ki](https://github.com/kiki-ki)) ([e2c85cc](https://github.com/kiki-ki/katanuki/commit/e2c85cc522a9fb56f28ae9a23d1b9dcdbd13554d))
* **presets:** write auxiliary words in kana in the standard rules ([#77](https://github.com/kiki-ki/katanuki/issues/77)) ([@kiki-ki](https://github.com/kiki-ki)) ([6869fe7](https://github.com/kiki-ki/katanuki/commit/6869fe72df637c53813f8a30a9967c53c247a097))
* support go install, with the dictionary as a module ([#82](https://github.com/kiki-ki/katanuki/issues/82)) ([@kiki-ki](https://github.com/kiki-ki)) ([d218b57](https://github.com/kiki-ki/katanuki/commit/d218b570a0d9f2d7192d7fff749266304b3db529))

## [0.6.0](https://github.com/kiki-ki/katanuki/compare/v0.5.1...v0.6.0) (2026-12-31)


### ⚠ BREAKING CHANGES

* **rule:** write candidates in suggest, and raise the version of katanuki.yaml to 2 ([#74](https://github.com/kiki-ki/katanuki/issues/74))
* **cli:** print one JSON object and tell reasons from messages ([#73](https://github.com/kiki-ki/katanuki/issues/73))
* **rule:** match exceptions in any inflected form and with variables ([#71](https://github.com/kiki-ki/katanuki/issues/71))

### Features

* **cli:** print one JSON object and tell reasons from messages ([#73](https://github.com/kiki-ki/katanuki/issues/73)) ([@kiki-ki](https://github.com/kiki-ki)) ([1cfdc15](https://github.com/kiki-ki/katanuki/commit/1cfdc154447cfdbb01c68017137041873ea9ed94))
* **rule:** match exceptions in any inflected form and with variables ([#71](https://github.com/kiki-ki/katanuki/issues/71)) ([@kiki-ki](https://github.com/kiki-ki)) ([6412ace](https://github.com/kiki-ki/katanuki/commit/6412acedf8f363d87a0fdaa502f64308171b5c6f))
* **rule:** write candidates in suggest, and raise the version of katanuki.yaml to 2 ([#74](https://github.com/kiki-ki/katanuki/issues/74)) ([@kiki-ki](https://github.com/kiki-ki)) ([9ea8bb2](https://github.com/kiki-ki/katanuki/commit/9ea8bb2d4d58f574a3ec61c5edf1b13988a87c01))


### Bug Fixes

* **engine:** let other rules match where a rule has an exception ([#70](https://github.com/kiki-ki/katanuki/issues/70)) ([@kiki-ki](https://github.com/kiki-ki)) ([2f13c34](https://github.com/kiki-ki/katanuki/commit/2f13c348ad46ad0eb691d5ce6f0ee44fd3fcff6d))

## [0.5.1](https://github.com/kiki-ki/katanuki/compare/v0.5.0...v0.5.1) (2026-12-31)


### Bug Fixes

* **doc:** do not crash on a quotation left open at the end of a file ([#65](https://github.com/kiki-ki/katanuki/issues/65)) ([@kiki-ki](https://github.com/kiki-ki)) ([721f2cd](https://github.com/kiki-ki/katanuki/commit/721f2cdf9c2700e14fb722573208b1868cdeca98))
* **doc:** read Markdown once so that fixes leave code, templates and link labels alone ([#69](https://github.com/kiki-ki/katanuki/issues/69)) ([@kiki-ki](https://github.com/kiki-ki)) ([0f5a340](https://github.com/kiki-ki/katanuki/commit/0f5a34040d24c89760c40c207110b62f96839a4e))
* **engine:** only write inflected forms that are correct Japanese ([#64](https://github.com/kiki-ki/katanuki/issues/64)) ([@kiki-ki](https://github.com/kiki-ki)) ([1f3f65c](https://github.com/kiki-ki/katanuki/commit/1f3f65ca2956149374e7ab9e044ec1d6aeea7e00))
* keep code and quotations apart from the text that rules match ([#68](https://github.com/kiki-ki/katanuki/issues/68)) ([@kiki-ki](https://github.com/kiki-ki)) ([41ad60c](https://github.com/kiki-ki/katanuki/commit/41ad60c5587140b42cbf67ea66027e9990efc152))

## [0.5.0](https://github.com/kiki-ki/katanuki/compare/v0.4.0...v0.5.0) (2026-12-31)


### Features

* add style.spelling to find words written in more than one way ([#57](https://github.com/kiki-ki/katanuki/issues/57)) ([@kiki-ki](https://github.com/kiki-ki)) ([314fc57](https://github.com/kiki-ki/katanuki/commit/314fc57ef2dfce855a24b89e3aed4de3395a04e5))
* check the spacing between Japanese and Latin letters ([#59](https://github.com/kiki-ki/katanuki/issues/59)) ([@kiki-ki](https://github.com/kiki-ki)) ([f3fa000](https://github.com/kiki-ki/katanuki/commit/f3fa000a79c7d6718332c23091fb8a8bbc1402b4))
* let a project leave out files ([#55](https://github.com/kiki-ki/katanuki/issues/55)) ([@kiki-ki](https://github.com/kiki-ki)) ([5250ef0](https://github.com/kiki-ki/katanuki/commit/5250ef02dcba74ca2e12358a7dfbbad222c8e86f))
* let the GitHub Action check whole documents ([#56](https://github.com/kiki-ki/katanuki/issues/56)) ([@kiki-ki](https://github.com/kiki-ki)) ([f1c139c](https://github.com/kiki-ki/katanuki/commit/f1c139c6aeb6828c4a996d207f2af302cf86c8be))


### Performance Improvements

* check many files faster and with less memory ([#61](https://github.com/kiki-ki/katanuki/issues/61)) ([@kiki-ki](https://github.com/kiki-ki)) ([9c6251e](https://github.com/kiki-ki/katanuki/commit/9c6251ebed189b0f1a4298691472086261713c8d))

## [0.4.0](https://github.com/kiki-ki/katanuki/compare/v0.3.0...v0.4.0) (2026-12-29)


### Features

* add a GitHub Action for pull requests ([#26](https://github.com/kiki-ki/katanuki/issues/26)) ([@kiki-ki](https://github.com/kiki-ki)) ([ce369d9](https://github.com/kiki-ki/katanuki/commit/ce369d95fab69b2dafedd5d1d4164231520e3cbc))
* add an optional rule set for vague wording ([#40](https://github.com/kiki-ki/katanuki/issues/40)) ([@kiki-ki](https://github.com/kiki-ki)) ([bfa6ec8](https://github.com/kiki-ki/katanuki/commit/bfa6ec8f4d48a5c187809bd95ec2f545afde4067))
* add style.repeat-tari to find たり used only once ([#44](https://github.com/kiki-ki/katanuki/issues/44)) ([@kiki-ki](https://github.com/kiki-ki)) ([b434f8e](https://github.com/kiki-ki/katanuki/commit/b434f8eed6f0ff50363b0698483a4ab1531704d7))
* **engine:** use UniDic as the built-in dictionary ([#48](https://github.com/kiki-ki/katanuki/issues/48)) ([@kiki-ki](https://github.com/kiki-ki)) ([24b004f](https://github.com/kiki-ki/katanuki/commit/24b004ff36bd6b0f34164b59e5e7d39c3616e84a))


### Bug Fixes

* do not crash on a quotation right after an opening parenthesis ([#39](https://github.com/kiki-ki/katanuki/issues/39)) ([@kiki-ki](https://github.com/kiki-ki)) ([9c22bc0](https://github.com/kiki-ki/katanuki/commit/9c22bc09afe67b180dc3814925668dfe5720c5d6))
* **engine:** make spelling replacements safe to apply ([#41](https://github.com/kiki-ki/katanuki/issues/41)) ([@kiki-ki](https://github.com/kiki-ki)) ([9996185](https://github.com/kiki-ki/katanuki/commit/99961852a6c4ed3fc7ed16e16ac8f06abf4f71be))
* **engine:** only suggest when the noun belongs to a list or a compound ([#52](https://github.com/kiki-ki/katanuki/issues/52)) ([@kiki-ki](https://github.com/kiki-ki)) ([c2dbc72](https://github.com/kiki-ki/katanuki/commit/c2dbc72fb07bae4e9c60be850a22bbdba7d6f4f5))

## [0.3.0](https://github.com/kiki-ki/katanuki/compare/v0.2.0...v0.3.0) (2026-12-29)


### Features

* add --changed-since to check only what a branch changes ([#31](https://github.com/kiki-ki/katanuki/issues/31)) ([@kiki-ki](https://github.com/kiki-ki)) ([f24f962](https://github.com/kiki-ki/katanuki/commit/f24f96208635a392fd07b9f12f15db6b1866df24))
* say so when a check finds nothing ([#30](https://github.com/kiki-ki/katanuki/issues/30)) ([@kiki-ki](https://github.com/kiki-ki)) ([b4a30d5](https://github.com/kiki-ki/katanuki/commit/b4a30d5257e46fbcab1a6e8825cc9e3c03314fa9))


### Bug Fixes

* follow renames when looking only at changed lines ([#32](https://github.com/kiki-ki/katanuki/issues/32)) ([@kiki-ki](https://github.com/kiki-ki)) ([3c4a96c](https://github.com/kiki-ki/katanuki/commit/3c4a96cf566c9be6664b10789d8dc62b992f1c2d))


### Performance Improvements

* make check faster on many files ([#22](https://github.com/kiki-ki/katanuki/issues/22)) ([@kiki-ki](https://github.com/kiki-ki)) ([4322137](https://github.com/kiki-ki/katanuki/commit/4322137d73d99a34c8be28523f745a984bba0e92))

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

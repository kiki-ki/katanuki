# Changelog

## 0.1.0 (2026-12-29)


### ⚠ BREAKING CHANGES

* define rules by ID in katanuki.yaml

### Features

* add katanuki, a CLI to align Japanese wording with rules ([@kiki-ki](https://github.com/kiki-ki)) ([81c99cd](https://github.com/kiki-ki/katanuki/commit/81c99cdc692fcbdc1210ba0c67cf0badf1f38ab9))
* **cli:** check only changed lines and show how to act on findings ([@kiki-ki](https://github.com/kiki-ki)) ([c7c5c36](https://github.com/kiki-ki/katanuki/commit/c7c5c36fe16ac2815d191f7cc0129a60ce3270d2))
* define rules by ID in katanuki.yaml ([@kiki-ki](https://github.com/kiki-ki)) ([5577484](https://github.com/kiki-ki/katanuki/commit/55774842f168fd3373e9b8a8f9225bae9e6ae1e4))
* **katas:** keep only sentence patterns in the standard rules ([@kiki-ki](https://github.com/kiki-ki)) ([7070ef7](https://github.com/kiki-ki/katanuki/commit/7070ef751394b3847df7db161adf2c44df4f349f))
* **rule:** publish a JSON Schema and reject what it rejects ([@kiki-ki](https://github.com/kiki-ki)) ([27da2ae](https://github.com/kiki-ki/katanuki/commit/27da2ae436dfdabce4a3694ef98e88656e24dc8f))


### Bug Fixes

* **engine:** keep nouns that take modifiers before が ([@kiki-ki](https://github.com/kiki-ki)) ([01ae6ed](https://github.com/kiki-ki/katanuki/commit/01ae6ed8a4be02445870516195862bc68b80286a))
* **engine:** read verb endings from a conjugation table ([@kiki-ki](https://github.com/kiki-ki)) ([3416094](https://github.com/kiki-ki/katanuki/commit/34160949851a4e315d758ebf892135b9a4214da3))
* leave front matter alone and reject what cannot be checked ([@kiki-ki](https://github.com/kiki-ki)) ([4a6163c](https://github.com/kiki-ki/katanuki/commit/4a6163c83a24269949932c7aa90e47966a07b9c4))
* **rule:** reject line breaks in replace ([@kiki-ki](https://github.com/kiki-ki)) ([c2a84b2](https://github.com/kiki-ki/katanuki/commit/c2a84b2e717f8fb7c167d1aa4e281bdf9fd48bcb))

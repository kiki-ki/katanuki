# AGENTS.md

Read [README.md](README.md) first. `make help` lists the commands.

## Design

- **Do one thing well.** Handle only what can be decided mechanically. Leave judgement to the writer or the agent.
- **Work with other programs.** Treat the exit codes and `--json` as a public interface.
- **KISS and YAGNI.** Remove before adding. Build nothing for a case that does not exist yet.
- **SSOT.** Write each value, rule and explanation once. Derive it or link to it elsewhere.
- **Data over control flow.** When states or branches get complicated, rethink the data structure before adding logic.
- **Structure over comments.** Use names, types, the schema and tests. Comment only on what they cannot show.

## Changing behavior

- `fix` must never change the meaning. When in doubt, only suggest.
- Before changing a standard rule, parsing or matching, run `make compare`. It shows which findings and fixes change on the Japanese pages of the Kubernetes website. Read them: tests alone miss false positives. When its rules do not reach the change, add one to `internal/compare/katanuki.yaml`.
- Put a new check where the descriptions of `rules` and `style` in the schema say.
- Keep `katanuki.schema.json` where it is. Users' `katanuki.yaml` refers to its URL.

## Standard rules

- Add only what suits almost any document and comes from a public guideline.
- List the guidelines at the top of the file, each with a short name and its URL. On the line of the rule's ID, write only that name and the section.

## Language

- Japanese for what users read to write documents and rules: the README, the guide of `katanuki --skill`, schema descriptions, standard rules
- English for everything else: messages, errors, `--help` and the command list taken from it, code comments, commits, pull requests

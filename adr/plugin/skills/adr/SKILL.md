---
name: adr
description: Find, read and write architecture decision records with the adr tool. Use before a choice between real alternatives, when a change may contradict an earlier decision, when the user asks why something is built as it is, and when a decision needs recording.
allowed-tools: Bash(adr *)
---

# Architecture decision records

A record captures one decision: the context, the options, the outcome and why. The records are the files of `docs/decisions`. For another directory, put `--dir` first: `adr --dir=docs/adr list`. The tool owns the numbering, the template and the format, so create and read records with `adr` and let `adr check` tell what is wrong with one. The repository's own rules win over this skill: its `AGENTS.md` says what needs a record there. A routine implementation choice inside one module needs none.

## Before deciding

Look for what was decided already, and ask the user before a change that contradicts it. Read a record in the smallest form that answers the question:

    adr search session storage     # sections that match the words, best first; matches word endings and typos, not meaning
    adr list                       # every record, with `superseded by 0005` where a newer one replaces it
    adr show 2                     # what was decided: the outcome and its consequences
    adr show 2 --section=context,arguments   # context, options, outcome, consequences or arguments
    adr show 2 --full              # the whole record

`search` prints `<number> <section>: <title>`, so a line leads to the next command: `0002 consequences: Report exemptions` leads to `adr show 2 --section=consequences`. A superseded record is history: follow `superseded by` to the one in force.

## Writing a record

Write one only for a decision the user has made. While it is open, put the options to the user and ask.

    adr new "Store sessions in files"           # creates the next record from the template and prints its path
    adr new "Move sessions to a database" --supersedes=2

`new` leaves the template unfilled. Write the draft in the file it printed and replace every placeholder. Keep to what was decided and why, in plain declarative English, and link primary sources for claims about platforms and tools. Give at least two options, each with at least one good and one bad argument, so that the trade-off is explicit. Name the module or the behavior, never source files, lines or paths: code moves on while the record stays. Say in the consequences what the decision affects: modules, contracts and costs.

Run `adr check`, which prints nothing when the records are right; fix each problem it reports in the file and run it again. On a branch, also run `adr check git origin/main` (or the branch the pull request targets): it also warns of each record that the base branch has and the branch changed or deleted. It needs the whole history of the repository.

Link the record from what it affects: the section of the architecture document or the code comment, and the README if it changes the scope.

## Accepted records

A record that the base branch holds is accepted, and an accepted record is never edited, even to fix a typo or to mark it replaced. There is no `Status:` line to keep. To change a decision, write a new record with `--supersedes=<number>`; the old one then shows as `superseded by` without being touched. A record captures one decision, so a newer record supersedes an older one whole, never in part. A draft that the branch added may be edited freely until it is merged.

`adr help new` explains a command, `adr version` prints the version and `adr doctor` checks the setup.

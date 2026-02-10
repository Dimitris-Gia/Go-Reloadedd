# PRD Template - go-reloaded (Week 1 Deliverable)

Keep this document short (aim for 1-2 pages). The subject + audit examples are the source of truth.

---

## 1. Problem Statement

We need to build a Go command-line program that reads a text file,
applies a series of transformation rules (markers, punctuation, quotes,
and article correction), and writes the transformed text to an output file.

## 2. User / Use Case

The primary user is a student who runs a CLI tool.
The user provides an input text file and expects a normalized output
according to the project rules (markers, punctuation, quotes, and `a/an`). 


## 3. CLI Contract

- Command: `go run . sample.txt result.txt`
- Inputs:
  - `sample.txt`: path to a readable text file
  - `result.txt`: path to write the transformed text
- Output:
  - The full transformed text written to `result.txt`
- Error handling expectations (decide and document):
  - What happens if args are missing? If arguments are missing, the program prints an error message `Please enter 2 arguments: input file and output file.`.
  - What happens if input file doesn't exist? If the input file does not exist, the program exits with an error `Error reading input file: open sample.txt: no such file or directory`.
  - What happens if output file can't be created? If the output file cannot be created, the program reports the failure `Error writing output file:`.

## 4. Functional Requirements (Rules)

Document the rules in your own words with at least one example each.

### 4.1 Marker Conversions

- `(hex)`: convert the *previous word* (hexadecimal) to decimal
  - Example: `1E (hex)` -> `30`
- `(bin)`: convert the *previous word* (binary) to decimal
  - Example: `10 (bin)` -> `2`

  ---

if there is text `(hex)` in the text in the input file, convert the *previous word* (hexadecimal) to decimal 
   - Example: `AA (hex)` -> `170`

if there is text `(bin)` in the text in the input file, convert the *previous word* (binary) to decimal 
   - Example: `01 (bin)` -> `1`


### 4.2 Case Transformations

- `(up)`, `(low)`, `(cap)`: apply to the *previous word*
  - Example: `go (up)` -> `GO`
- `(up, N)`, `(low, N)`, `(cap, N)`: apply to the *previous N words*
  - Example: `so exciting (up, 2)` -> `SO EXCITING`

  ---

if there is text `(up)` in the text in the input file, convert the *previous word* from lower cases to upper cases and remove the `(up)`.
   - Example: `Let's go for a walk (up)` -> `Let's go for a WALK`

if there is text `(low)` in the text in the input file, convert the *previous word* from upper cases to lower cases and remove the `(low)`.
   - Example: `Let's go for a WALK (low)` -> `Let's go for a walk`

if there is text `(cap)` in the text in the input file, capitalize *previous word* and remove the `(cap)`.
   - Example: `Let's go for a walk (cap)` -> `Let's go for a Walk`

if there is a number next to the `(up)`, `(low)`, `(cap)` for example : `(up, n)`, `(low, n)`, `(cap, n)`, apply the previous rules to n number of *previous words* .
 - Example: `Let's go for a walk (up, 3)` -> `Let's go FOR A WALK`


### 4.3 Punctuation Formatting

Rules to cover:
- `. , ! ? : ;` should attach to the previous word
- there should be a space after punctuation (unless end of text)
- punctuation groups like `...` or `!?` stay grouped (no spaces inside the group)

Include at least 2 examples here (one with groups).

---

Punctuation marks attach to the previous word with no space before them.
There must be exactly one space after punctuation unless it is the end of text.

Punctuation groups such as "..." or "!?" remain grouped.


- Example: `Let's go for a walk ! ok ?` -> `Let's go for a walk! ok?`
- Example: `Let's go for a walk !!!! ok ?!` -> `Let's go for a walk!!!! ok?!`


### 4.4 Quotes With Apostrophes

- `'` always appears in pairs and wraps word(s)
- remove spaces immediately inside the quotes

Include 1 example with one word and 1 example with multiple words.

---

Quotes always come in pairs and wrap words or phrases.
Spaces immediately inside quotes are removed.

- Example (single word): ` hello ` -> `hello`
- Example (multiple words): ` very cool feature ` -> `very cool feature`


### 4.5 `a` -> `an`

- Replace `a` with `an` if the next word starts with:
  - a vowel (`a,e,i,o,u`) OR `h`

Include 2 examples (one vowel, one `h`).

---

The article "a" becomes "an" if the next word starts with a vowel or 'h'.

- Example (with vowel): `a apple` -> `an apple`
- Example (with `h`): `a honest mistake` -> `an honest mistake`


## 5. Non-Goals (Out of Scope)

Be explicit to avoid overbuilding. Example ideas:
- No external packages (standard library only)
- No "smart" grammar beyond `a` -> `an` rule
- No need to support advanced typography rules unless specified
- No semantic or contextual language understanding (the tool only applies rule-based text transformations).
- No support for malformed or partially written markers (e.g., (up, x)), (hex without closing parenthesis).
- No validation that (hex) or (bin) values are truly valid numbers beyond basic conversion attempt.
- No support for nested or chained markers beyond what naturally works with the rule pipeline.
- No interactive CLI mode — tool runs once per command with file input/output only.
- No performance optimization for very large files (correctness over optimization).
- No localization or language rules beyond English vowels + h for the a/an conversion rule.

## 6. Acceptance Criteria

### 6.1 Audit Cases

List the audit cases you will include as tests (copy the input + expected output).

- [ ] Audit case 1: 
it (cap) was the best of times, it was the worst of times (up) , it was the age of wisdom, it was the age of foolishness (cap, 6) , it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, IT WAS THE (low, 3) winter of despair.
- [ ] Expected Result:
It was the best of times, it was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, it was the winter of despair.

- [ ] Audit case 2:
Simply add 42 (hex) and 10 (bin) and you will see the result is 68.
- [ ] Expected Result:
Simply add 66 and 2 and you will see the result is 68.

- [ ] Audit case 3:
There is no greater agony than bearing a untold story inside you.
- [ ] Expected Result:
There is no greater agony than bearing an untold story inside you.

- [ ] Audit case 4:
Punctuation tests are ... kinda boring ,what do you think ?
- [ ] Expected Result:
Punctuation tests are... kinda boring, what do you think?

### 6.2 Additional Golden Tests (Minimum 2-3)

Add 2-3 extra tests that you expect will catch edge cases.

- [ ] Extra test 1: 
Welcome to the Brooklyn Bridge (cap, 2)
- [ ] Expected Result:
Welcome to the Brooklyn Bridge
- [ ] Extra test 2:
hello world (up, 2) !
- [ ] Expected Result:
HELLO WORLD!
- [ ] Extra test 3:
He said : ' hello world ' !
- [ ] Expected Result:
He said: 'hello world'!

## 7. Implementation Approach (High Level)

Pick one:
- Pipeline
- Finite State Machine (FSM)

### Decision Summary

- We choose: Pipeline
- Because: It is easier to implement, test and debug
- Tradeoffs we accept: more memory, multiple logical passes

### Sketch (1 diagram)

Add a simple diagram (ASCII is fine):

- Pipeline example: [ Read File ]
      ↓
[ Tokenize Text ]
(split into words, markers, punctuation, quotes)
      ↓
[ Apply Marker Rules ]
(hex/bin/up/low/cap with N handling)
      ↓
[ Case Fix Stage ]
(apply multi-word transformations)
      ↓
[ Punctuation Formatter ]
(attach .,!?;: to previous word, fix spacing)
      ↓
[ Quote Formatter ]
(remove inner spaces between ' ')
      ↓
[ a → an Rule ]
(check next word starts with vowel or h)
      ↓
[ Join Tokens ]
      ↓
[ Write Output File ]



## 8. Milestones (Next Week Plan)

3-5 milestones, each testable:

1. Implement file I/O and CLI argument validation
(read input file and write output file correctly)
2. Build tokenizer and token joiner
(convert text → tokens → rebuilt text safely)
3. Implement marker transformations with unit tests
(hex), (bin), (up), (low), (cap, N)
4. Implement punctuation and quote formatting rules
(punctuation spacing + apostrophe pairing)
5. Implement a → an rule and run end-to-end integration tests

## 9. Risks / Open Questions

Risk: overlapping rules may conflict
Risk: punctuation near markers
Question: how to handle malformed markers?


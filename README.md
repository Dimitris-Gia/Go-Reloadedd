go-reloaded

go-reloaded is a Go CLI program that reads a text file, applies a set of rule-based text transformations, and writes the result to an output file.

Usage
go run . input.txt output.txt

Errors

Missing arguments → Please enter 2 args

Input file missing → input.txt does not exist

Output file cannot be created → cannot create output.txt file

Transformations
Numeric Markers

(hex) → converts previous hexadecimal number to decimal

(bin) → converts previous binary number to decimal

AA (hex) → 170
01 (bin) → 1

Case Markers

Markers apply to the previous word(s) and are removed.

(up) / (low) / (cap)

(up, N) / (low, N) / (cap, N)

hello world (up, 2) → HELLO WORLD

Punctuation

. , ! ? : ; attach to the previous word

One space after punctuation

Punctuation groups are preserved

hello , world ! → hello, world!

Quotes

Quotes always come in pairs

No spaces immediately inside quotes

' hello world ' → 'hello world'

Article Rule

a becomes an if the next word starts with a vowel or h

a apple → an apple

Constraints

Standard library only

No semantic or grammar analysis

No malformed marker handling

Example

Input

Simply add 42 (hex) and 10 (bin).


Output

Simply add 66 and 2.
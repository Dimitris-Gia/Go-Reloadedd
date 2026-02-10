// Command reloaded is a small CLI that reads a text file, processes its
// contents using the `reloaded` text utilities, and writes the result to
// an output file. Usage: `reloaded <input-file> <output-file>`.
package main

import (
	"os"

	reloaded "reloaded/code/functions"
)

func main() {
	if len(os.Args) != 3 {
		println("Please enter 2 arguments: input file and output file.")
		return
	}
	input := os.Args[1]
	output := os.Args[2]

	text, err := os.ReadFile(input)
	if err != nil {
		println("Error reading input file:", err.Error())
		return
	}
	textS := string(text)
	textS = reloaded.ProcessText(textS)
	text = []byte(textS)
	err = os.WriteFile(output, text, 0o666)
	if err != nil {
		println("Error writing output file:", err.Error())
		return
	}
}

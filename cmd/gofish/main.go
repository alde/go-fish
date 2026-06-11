package main

import (
	"encoding/json"
	"fmt"
	"os"

	gofish "github.com/alde/go-fish"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: gofish <filename> [filename...]")
		os.Exit(1)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")

	for _, name := range os.Args[1:] {
		r := gofish.Parse(name)
		if err := enc.Encode(r); err != nil {
			fmt.Fprintf(os.Stderr, "error encoding %q: %v\n", name, err)
			os.Exit(1)
		}
	}
}

package main

import (
	"ascii-art/functions"
	"os"
	"strings"
	"fmt"
)

func main() {

	if len(os.Args) != 2 {
		return
	}

	input := os.Args[1]

	input = strings.ReplaceAll(input, "\\n", "\n")

	if input == "" || input == "\n" {
		fmt.Print(input)
		return
	}

	banner, err := functions.LoadBanner("standard.txt")
	if err != nil {
		return
	}

	w := os.Stdout
	functions.RenderLine(input, banner, w)

}

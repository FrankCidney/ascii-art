package functions

import (
	"fmt"
	"io"
	"strings"
)

func RenderLine(line string, banner map[rune][]string, w io.Writer) error {

	lines := strings.Split(line, "\n")

	for _, l := range lines {
		if l == "" {
			PrintEmptyLine(w)
			continue
		}
		
		output := make([]string, 8)
		for _, c := range l {
			art, ok := banner[c]
			if !ok {
				// art = banner['?']
				return fmt.Errorf("invalid character")
			}
			for row := 0; row < 8; row++ {
				output[row] += art[row]
			}
		}
		for _, row := range output {
			fmt.Fprintln(w, row)
		}
	
	}
	return nil
}

func PrintEmptyLine(w io.Writer) {
	fmt.Fprintln(w)
	
}

package banner

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestLoadBanner(t *testing.T) {
	t.Run("Happy path", func(t *testing.T) {
		file := "./testdata/ascii_valid.txt"

		if err := LoadBanner(file); err != nil {
			t.Fatalf("expected error = nil, got %v", err)
		}

		// expected := []string{"           \n    /\     \n   /  \    \n  / /\ \   \n / ____ \  \n/_/    \_\ \n           \n           \n"}

		val, err := GetArtValue('A')
		if err != nil {
			t.Fatalf("expected error = nil, got %v", err)
		}

		if len(val) != 8 {
			t.Fatalf("expected 8 lines, got %d", val)
		}

		for i, line := range val {
			if line == "" {
				t.Fatalf("line %d is empty", i)
			}
		}
	})

	t.Run("fails when file cannot be read", func(t *testing.T) {
		// TODO: Add more reading errors if possible
		file := "doesnotexist.txt"

		// TODO: Maybe check for specific defined errors as opposed to if err == nil
		if err := LoadBanner(file); err == nil {
			t.Fatalf("expected error: %v, got nil", err)
		}
	})

	t.Run("extra blanklines should pass", func(t *testing.T) {
		file := "ascii_extra_newlines.txt"
		if err := LoadBanner(file); err != nil {
			t.Fatalf("expected err = nil, got %v", err)
		}
	})

	t.Run("fails when banner file has invalid characters", func(t *testing.T) {
		tests := []struct {
			name string
			file string
		}{
			{"character length is not equal to 8", "./testdata/ascii_invalid_char_length.txt"},
			{"missing characters", "./testdata/ascii_missing_chars.txt"}, // 
			{"invalid characters", "./testdata/ascii_invalid_chars.txt"}, // should error cause char length would be invalid
			{"missing last newline", "./testdata/ascii_missing_last_newline.txt"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				if err := LoadBanner(tt.file); err == nil {
					t.Fatalf("expected error: %v, got nil", err)
				}
			})
		}
	})
}

func TestGetArtValue(t *testing.T) {
	t.Run("Happy path", func(t *testing.T) {
		// Setup
		file := "./testdata/ascii_valid.txt"

		if err := LoadBanner(file); err != nil {
			t.Fatalf("expected err = nil, got %v", err)
		}

		// Test
		for i := 32; i < 127; i++ {
			t.Run(fmt.Sprintf("rune %d", i), func(t *testing.T) {
				val, err := GetArtValue(rune(i))
				if err != nil {
					t.Fatalf("expected error = nil, got %v", err)
				}

				if len(val) != 8 {
					t.Fatalf("expected 8 lines, got %d", val)
				}
			})
		}
	})

	t.Run("fails when input character is not allowed ascii", func(t *testing.T) {
		val, err := GetArtValue('\t')
		if err == nil {
			t.Fatalf("expected error: %v, got nil", err)
		}
	})
}

func TestPrintArt(t *testing.T) {
	t.Run("Happy path", func(t *testing.T) {
		// Setup
		file := "./testdata/ascii_valid.txt"
		var buf bytes.Buffer

		if err := LoadBanner(file); err != nil {
			t.Fatalf("expected err = nil, got %v", err)
		}

		// Test
		err := PrintArt(&buf, "AB")
		if err != nil {
			t.Fatalf("expected err = nil, got %v", err)
		}

		got := buf.String()

		// Test that structure of the output is right, as opposed to testing exact expected ascii values, cause that would mean whenever the representation changes
		// the tests would have to change
		
		// The print/render function should write something to the writer
		if got == "" {
			t.Fatal("expected output, got empty string")
		}

		// lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
		// if len(lines) != 8 {
		// 	t.Fatalf("expected 8 lines, got %d", len(lines))
		// }
	})

	t.Run("fails when input character is not allowed ascii", func(t *testing.T) {
		var buf bytes.Buffer

		err := PrintArt(&buf, "\t")
		if err == nil {
			t.Fatalf("expected err: %v, got nil", err)
		}
	})
}

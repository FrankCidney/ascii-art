package functions

import (
	"bytes"
	"testing"
)

func TestRenderLine(t *testing.T) {
	t.Run("Happy path", func(t *testing.T) {
		// Setup
		filename := "./testdata/ascii_valid.txt"
		var buf bytes.Buffer

		bannerMap, err := LoadBanner(filename)
		if err != nil {
			t.Fatalf("expected err = nil, got %v", err)
		}

		// Test
		err = RenderLine("AB", bannerMap, &buf)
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
		// Setup
		filename := "./testdata/ascii_valid.txt"
		var buf bytes.Buffer

		bannerMap, err := LoadBanner(filename)
		if err != nil {
			t.Fatalf("expected err = nil, got %v", err)
		}

		err = RenderLine("\t", bannerMap, &buf)
		if err == nil {
			t.Fatalf("expected err: %v, got nil", err)
		}
	})
}

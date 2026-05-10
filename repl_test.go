package main

import (
	"testing"
)


func TestCleanInput(t *testing.T){
	cases := []struct {
		input string
		expected []string
	}{
		{
			input: " hello world ",
			expected: []string{"hello", "world"},
		},
	}

	for _, c := range cases {
		actual := CleanInput(c.input)
		if len(actual) == 0 {
			t.Errorf("actual is empty list")
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Fatalf("expected: %v, got: %v", expectedWord, word)
			}
		}
	}
}

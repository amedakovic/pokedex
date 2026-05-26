package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "HEllo  WOrLD  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "  pickachu  charizard  ",
			expected: []string{"pickachu", "charizard"},
		},
		{
			input:    "  __test_turtle    ",
			expected: []string{"__test_turtle"},
		},
	}
	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Lenghts do not match %v %v", actual, c.expected)
			t.Fail()
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				//err := fmt.Sprintf("Words %s-%s do not match", word, expectedWord)
				t.Errorf("Words do not match %v-%v", word, expectedWord)
				t.Fail()
			}
		}
	}
}

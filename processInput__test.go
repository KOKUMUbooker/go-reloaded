package main

import  "testing"

type TestGroup struct {
	name string
	input string
	expected string
}

func TestProcessInput(t *testing.T) {
    tests := [] TestGroup {
        {
            name: "hex conversion",
            input: "1E (hex) files were added",
            expected: "30 files were added",
        },
        {
            name: "binary conversion",
            input: "10 (bin) years",
            expected: "2 years",
        },
		{
            name: "up test",
            input: "Ready, set, go (up) !",
            expected: "Ready, set, GO!",
        },
		{
            name: "low test",
            input: "I should stop SHOUTING (low)",
            expected: "I should stop shouting",
        },
		{
            name: "cap test",
            input: "Welcome to the Brooklyn bridge (cap)",
            expected: "Welcome to the Brooklyn Bridge",
        },
		{
            name: "parametized cap test",
            input: "This is so exciting (up, 2)",
            expected: "This is SO EXCITING",
        },
		{
            name: "punctiations test",
            input: "I was sitting over there ,and then BAMM !!",
            expected: "I was sitting over there, and then BAMM!!",
        },
		{
            name: "grouped punctiations test",
            input: "I was thinking ... You were right",
            expected: "I was thinking... You were right",
        },
		{
            name: "apostrophe test",
            input: "As Elton John said: ' I am the most well-known homosexual in the world '",
            expected: "As Elton John said: 'I am the most well-known homosexual in the world'",
        },
		{
            name: "vowel test",
            input: "There it was. A amazing rock!",
            expected: "There it was. An amazing rock!",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := ProcessInput(tt.input)
            if result != tt.expected {
                t.Errorf("got %q, want %q", result, tt.expected)
            }
        })
    }
}

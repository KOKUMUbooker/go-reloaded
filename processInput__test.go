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
            name: "hex conversion(lower case)",
            input: "1e (hex) files were added",
            expected: "30 files were added",
        },
        {
            name: "hex conversion(upper case)",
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
            name: "parameterized cap test",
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
        
		// Tests from the usage section of question
		{
            name: "usage test 1",
            input: "it (cap) was the best of times, it was the worst of times (up) , it was the age of wisdom, it was the age of foolishness (cap, 6) , it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, IT WAS THE (low, 3) winter of despair.",
            expected: "It was the best of times, it was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, it was the winter of despair.",
        },
		{
            name: "usage test 2",
            input: "Simply add 42 (hex) and 10 (bin) and you will see the result is 68.",
            expected: "Simply add 66 and 2 and you will see the result is 68.",
        },
		{
            name: "usage test 3",
            input: "There is no greater agony than bearing a untold story inside you.",
            expected: "There is no greater agony than bearing an untold story inside you.",
        },
		{
            name: "usage test 4",
            input: "Punctuation tests are ... kinda boring ,what do you think ?",
            expected: "Punctuation tests are... kinda boring, what do you think?",
        },
        {
            name: "usage test 5",
            input: "Don not be sad ,because sad backwards is das . And das not good",
            expected: "Don not be sad, because sad backwards is das. And das not good",
        },
        {
            name: "usage test 6",
            input: "harold wilson (cap, 2) : ' I am a optimist ,but a optimist who carries a raincoat .'",
            expected: "Harold Wilson: 'I am an optimist, but an optimist who carries a raincoat.'",
        },
        {
            name: "usage test 7",
            input: "If I make you BREAKFAST IN BED (low, 3) just say thank you instead of: how (cap) did you get in my house (up, 2) ?",
            expected: "If I make you breakfast in bed just say thank you instead of: How did you get in MY HOUSE?",
        },
    }
    
    for _, tableTest := range tests {
        tt := tableTest
        t.Run(tt.name, func(t *testing.T) {
            result := ProcessInput(tt.input)
            if result != tt.expected {
                t.Errorf("got %q, want %q", result, tt.expected)
            }
        })
    }
}

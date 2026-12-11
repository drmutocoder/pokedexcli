package main

import (
	"testing" 
	"fmt"
)

func TestCleanInput(t *testing.T){
	cases := []struct{
		input string
		expected []string
	}{
	
	{
	input: "hello world",
	expected: []string{"hello", "world"},
	},

	{
	input: "1234",
	expected: []string{"1234"},
	},

	{
	input: "BRING IT ON!",
	expected: []string{"bring", "it", "on!"},
	},
}
	for _,c := range cases{
		actual := cleanInput(c.input)

		if len(actual)!=len(c.expected){
			fmt.Printf("an error has occurred len of act is != len of c.expected\n")
		}
		for i := range actual{
			word := actual[i]
			expectedWord := c.expected[i]
			if expectedWord != word{
				fmt.Printf("an error has occured in func, word: %v expectedWord %v", word, expectedWord)
				t.Errorf("failure")
		}
	}
}
}

	




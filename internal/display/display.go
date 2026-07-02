package display

import (
	"fmt"

	"github.com/fatih/color"
)

func PrintPrompt(paragraph string) {
	fmt.Printf("%s\r\n", paragraph)
}

func PrintChar(ch byte, correct bool) {
	if correct {
		color.New(color.FgGreen).Print(string(ch))
	} else {
		color.New(color.FgRed).Print(string(ch))
	}
}

func PrintResults(total, wrong, wpm int, accuracy int) {
	fmt.Printf("\r\ncompleted. total characters typed: %d", total)
	fmt.Printf("\r\ntotal characters: %d\r\nwrong characters: %d\n\r", total, wrong)
	fmt.Printf("\r\nWPM is %d.\r\naccuracy: %d%% \n\r", wpm, accuracy)
}

package display

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/pratikkarelia25/tappy/internal/typing"
)

func PrintPassage(passage typing.Passage) {

	for _, ch := range passage {
		PrintChar(ch)
	}
}

// MoveCursorLeft moves the cursor back n columns without touching
// screen content, so the next PrintChar overwrites in place.
func MoveCursorLeft(n int) {
	fmt.Printf("\033[%dD", n)
}

func PrintChar(ch typing.Character) {
	switch ch.Status {
	case typing.Correct:
		color.New(color.FgHiGreen).Print(string(ch.Typed))
	case typing.Incorrect:
		color.New(color.FgHiRed).Print(string(ch.Expected))
	default:
		color.New(color.FgHiWhite).Print(string(ch.Expected))
	}
}

func PrintResults(total, wrong, wpm int, accuracy int) {
	fmt.Printf("\n\n\n\r\ncompleted. total characters typed: %d", total)
	fmt.Printf("\r\ntotal characters: %d\r\nwrong characters: %d\n\r", total, wrong)
	fmt.Printf("\r\nWPM is %d.\r\naccuracy: %d%% \n\r", wpm, accuracy)
}

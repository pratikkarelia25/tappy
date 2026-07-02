package session

import "github.com/pratikkarelia25/tappy/internal/display"

// Run drives the typing loop: it compares typed characters against
// paragraph, prints feedback for each one, and returns the total and
// wrong character counts once done fires.
func Run(paragraph string, char <-chan byte, done <-chan bool) (total, wrong int) {
	display.PrintPrompt(paragraph)
	runeSlice := []rune(paragraph)
	for {
		select {
		case b := <-char:
			correct := string(runeSlice[total]) == string(b)
			if !correct {
				wrong++
			}
			display.PrintChar(b, correct)
			total++
		case <-done:
			return total, wrong
		}
	}
}

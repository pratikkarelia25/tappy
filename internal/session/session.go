
package session
import (
	"github.com/pratikkarelia25/tappy/internal/display"
	"github.com/pratikkarelia25/tappy/internal/typing"
)

// Run drives the typing loop: it compares typed characters against
// passage, prints feedback for each one, and returns the total and
// wrong character counts once done fires.
func Run(passage typing.Passage, char <-chan byte, done <-chan bool) (total, wrong int) {
	display.PrintPassage(passage)
	display.MoveCursorLeft(len(passage))

	for {
		select {
		case ch := <-char:
			if ch == 8 || ch == 127{
				if total > 0 {
					passage[total-1].Status = typing.Untyped
					display.MoveCursorLeft(1)
					display.PrintChar(passage[total-1])
					display.MoveCursorLeft(1)
					total--
				}
			} else {
				if passage[total].Expected == rune(ch) {
					passage[total].Status = typing.Correct
				} else {
					passage[total].Status = typing.Incorrect
				}
				passage[total].Typed = rune(ch)
				display.PrintChar(passage[total])
				total++
			}

		case <-done:
			for i := range(total){
				if passage[i].Status == typing.Incorrect{
					wrong++
				}
			}
			return total, wrong
		}
	}
}

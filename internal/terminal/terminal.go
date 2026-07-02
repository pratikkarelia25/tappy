package terminal

import (
	"os"

	"golang.org/x/term"
)

const (
	byteLF    = 10
	byteCR    = 13
	byteCtrlC = 3
	byteEsc   = 27
)

// EnableRawMode puts stdin into raw mode and returns the previous state so
// it can be restored with Restore.
func EnableRawMode() (*term.State, error) {
	return term.MakeRaw(int(os.Stdin.Fd()))
}

// Restore puts stdin back into its original mode.
func Restore(oldState *term.State) error {
	return term.Restore(int(os.Stdin.Fd()), oldState)
}

// ReadInput reads raw bytes from stdin and forwards typed characters on
// char. It skips newline/carriage-return bytes and stops on Ctrl-C, Esc, or
// when done is closed/signaled.
func ReadInput(done <-chan bool, char chan<- byte) {
	buf := make([]byte, 1)
	for {
		select {
		case <-done:
			return
		default:
			os.Stdin.Read(buf)
			if buf[0] == byteLF || buf[0] == byteCR {
				continue
			}

			if buf[0] == byteCtrlC || buf[0] == byteEsc {
				return
			}
			char <- buf[0]
		}
	}
}

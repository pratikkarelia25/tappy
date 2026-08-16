package typing

type Status int

const (
	Untyped Status = iota
	Correct
	Incorrect
)

type Character struct {
	Expected rune
	Typed    rune
	Status   Status
}

type Passage []Character

// Convert turns raw text into a Passage, one Character per rune, all
// starting Untyped.
func Convert(text string) Passage {
	runes := []rune(text)
	newPassage := make(Passage, len(runes))

	for i, r := range runes {
		newPassage[i] = Character{
			Expected: r,
			Status:   Untyped,
		}
	}

	return newPassage
}

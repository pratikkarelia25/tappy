package main

import (
	"fmt"
	"time"

	"github.com/pratikkarelia25/tappy/internal/corpus"
	"github.com/pratikkarelia25/tappy/internal/display"
	"github.com/pratikkarelia25/tappy/internal/session"
	"github.com/pratikkarelia25/tappy/internal/stats"
	"github.com/pratikkarelia25/tappy/internal/terminal"
	"github.com/pratikkarelia25/tappy/internal/typing"
)

func main() {
	rawPassage, err := corpus.Load("data/test_data.txt")
	if err != nil {
		fmt.Println(err.Error())
	}

	passage := typing.Convert(rawPassage)

	oldState, err := terminal.EnableRawMode()

	if err != nil {
		fmt.Println(err.Error())
	}

	defer terminal.Restore(oldState)
	done := make(chan bool, 1)
	char := make(chan byte, 1)

	session.StartTimer(10*time.Second, done)

	go terminal.ReadInput(done, char)

	total, wrong := session.Run(passage, char, done)
	display.PrintResults(total, wrong, stats.CalculateWPM(total, 10), stats.CalculateAccuracy(total, wrong))
}

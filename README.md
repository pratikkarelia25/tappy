# tappy

A terminal-based typing speed test written in Go.

> **Status: ongoing project.** This is under active development — features, structure, and behavior may change.

## What it does

`tappy` shows a sentence in the terminal, times how fast you can type it, and reports your WPM and accuracy. Correct and incorrect characters are highlighted as you type.

## Usage

```sh
go run ./cmd/tappy
```

## Project structure

```
cmd/tappy/        entrypoint
internal/corpus/  loads the sentence to type
internal/terminal/ raw-mode stdin handling
internal/session/  timer + typing loop
internal/display/  terminal output/formatting
internal/stats/    WPM and accuracy calculations
data/              source sentences
```

## Roadmap

See [plan.md](plan.md) for current MVP scope and planned features.

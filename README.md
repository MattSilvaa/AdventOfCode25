# Advent of Code 2025

Solutions to [Advent of Code 2025](https://adventofcode.com/2025) puzzles in Go.

## Project Structure

```
.
├── go.mod
├── one/           # Day 1
│   ├── description.md
│   ├── main.go
│   └── input.txt
├── two/           # Day 2
│   └── ...
└── ...
```

## Running Solutions

Navigate to a day's directory and run:

```bash
cd one
go run main.go
```

Or run from the project root:

```bash
go run ./one
```

## Adding a New Day

1. Create a new directory (e.g., `two/` for Day 2)
2. Copy the template structure from an existing day
3. Paste your puzzle input into `input.txt`
4. Implement the solution in `main.go`

## Requirements

- Go 1.25 or later


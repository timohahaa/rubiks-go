package main

import (
	"fmt"
	"os"

	"github.com/timohahaa/rubiks-go/internal/trainer/xcross"
)

func main() {
	trainer, err := xcross.New(
		xcross.WithSlot(xcross.SlotFR),
		xcross.WithRotation(xcross.RotZ2),
		xcross.WithMinLength(4),
		xcross.WithMaxLength(8),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating trainer: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Generating scramble...")
	scramble, err := trainer.GenerateScramble()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating scramble: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Scramble: %s\n", scramble)
	fmt.Printf("Slot: %s\n", scramble.Slot)

	fmt.Println("Solving...")
	solutions, err := trainer.Solve(scramble)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error solving: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d solution(s):\n", len(solutions))
	for i, sol := range solutions {
		fmt.Printf("  %d. (%d moves) %s\n", i+1, sol.Len(), sol)
	}
}

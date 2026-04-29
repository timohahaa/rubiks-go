package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/timohahaa/rubiks-go/pkg/twophase"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: rubiks <54-char facelet string>\n")
		fmt.Fprintf(os.Stderr, "Example: rubiks UUUUUUUUURRRRRRRRRFFFFFFFFFDDDDDDDDDLLLLLLLLLBBBBBBBBB\n")
		os.Exit(1)
	}

	facelets := os.Args[1]

	fmt.Println("Initializing solver...")
	solver, err := twophase.NewSolver(twophase.WithMaxMoves(21))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing solver: %v\n", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	fmt.Println("Solving...")
	solution, err := solver.Solve(ctx, facelets)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Solution (%d moves): %s\n", solution.Len(), solution)
}

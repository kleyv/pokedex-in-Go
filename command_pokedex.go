package main

import (
	"errors"
	"fmt"
)

func commandPokedex(cfg *config, args ...string) error {
	if len(args) != 0 {
		return errors.New("Usage: pokedex")
	}

	if len(cfg.caughtPokemon) == 0 {
		return errors.New("You haven't caught any Pokemon yet")

	}

	fmt.Println("Your Pokedex:")
	for name := range cfg.caughtPokemon {
		fmt.Printf("\t - %s\n", name)
	}
	return nil
}

package main

import (
	"errors"
	"fmt"
	"math/rand"

	"github.com/kleyv/pokedexcli/internal/pokeapi"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	pokemonName := args[0]
	pokemon, err := cfg.pokeapiClient.GetPokemon(pokemonName)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	chance := 100 - rand.Float64()*float64(pokemon.BaseExperience)
	if chance < 80 {
		fmt.Printf("%s escaped!\n", pokemonName)
		return nil
	}

	if cfg.pokedex == nil {
		cfg.pokedex = make(map[string]pokeapi.Pokemon)
	}
	cfg.pokedex[pokemonName] = pokemon

	fmt.Printf("%s was caught!\n", pokemon.Name)

	return nil
}

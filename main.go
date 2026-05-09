package main

import (
	"time"

	"github.com/kleyv/pokedexcli/internal/pokeapi"
	"github.com/kleyv/pokedexcli/internal/pokecache"
)

func main() {
	cache := pokecache.NewCache(5 * time.Second)
	pokeClient := pokeapi.NewClient(5*time.Second, cache)

	cfg := &config{
		pokeapiClient: pokeClient,
	}
	startRepl(cfg)
}

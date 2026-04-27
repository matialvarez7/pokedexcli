package main

import (
	"errors"
	"fmt"
	"math/rand/v2"

	"github.com/matialvarez7/pokedexcli/internal/pokeapi"
)

func commandCatch(cfg *config, pokemonName ...string) error {
	if len(pokemonName) != 1 {
		return errors.New("Se necesita el nombre del pokemon")
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName[0])

	pokemon, err := cfg.pokeapiClient.PokemonInfo(pokemonName[0])

	catchPokemon(cfg, pokemon)

	if err != nil {
		return err
	}

	return nil
}

func catchPokemon(cfg *config, pokemon pokeapi.PokemonInfo) {
	umbral := max(100-pokemon.BaseExperience/2, 10)
	roll := rand.IntN(100)
	if roll < umbral {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		cfg.caughtPokemon[pokemon.Name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}
}

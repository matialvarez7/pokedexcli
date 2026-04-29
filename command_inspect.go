package main

import (
	"errors"
	"fmt"

	"github.com/matialvarez7/pokedexcli/internal/pokeapi"
)

func commandInspect(cfg *config, args ...string) error {

	if len(args) != 1 {
		return errors.New("Se necesita el nombre de 1 pokemon")
	}

	myPokemon, ok := cfg.caughtPokemon[args[0]]
	if !ok {
		fmt.Println("you have not caught that pokemon")
	} else {
		printInfo(myPokemon)
	}

	return nil
}

func printInfo(pokemon pokeapi.PokemonInfo) {
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("\t-%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, pokeType := range pokemon.Types {
		fmt.Printf("\t- %s\n", pokeType.Type.Name)
	}
}

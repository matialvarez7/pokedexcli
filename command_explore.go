package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config, locationName ...string) error {
	if len(locationName) != 1 {
		return errors.New("Se necesita el nombre del area")
	}

	pokemonEncounters, err := cfg.pokeapiClient.PokemonEncounters(locationName[0])
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", locationName[0])
	fmt.Println("Found Pokemon:")
	for _, pokemonEncounter := range pokemonEncounters {
		fmt.Printf("- %s\n", pokemonEncounter.Pokemon.Name)
	}

	return nil
}

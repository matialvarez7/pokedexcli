package main

import (
	"errors"
	"fmt"
)

func commandPokedex(cfg *config, args ...string) error {
	if len(args) > 0 {
		return errors.New("Error no se necesita pasar ningún argumento")
	}

	if len(cfg.caughtPokemon) == 0 {
		fmt.Println("You don't caught any pokemon")
		return nil
	}

	fmt.Println("Your pokedex:")
	for key := range cfg.caughtPokemon {
		fmt.Printf("\t- %s\n", key)
	}

	return nil
}

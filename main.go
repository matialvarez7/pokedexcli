package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/matialvarez7/pokedexcli/internal/pokeapi"
)

func main() {
	timeout := 5 * time.Second
	cacheInterval := 5 * time.Minute
	cfg := &config{
		pokeapiClient: pokeapi.NewClient(timeout, cacheInterval),
		caughtPokemon: map[string]pokeapi.PokemonInfo{},
	}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		success := scanner.Scan()
		if !success {
			fmt.Println("hubo un error en la lectura")
			break
		}

		input := scanner.Text()
		args := strings.Fields(strings.ToLower(input))
		selectedCommand, ok := getCommands()[args[0]]
		if !ok {
			fmt.Println("Unknown command")
			continue
		} else {
			err := selectedCommand.callback(cfg, args[1:]...)
			if err != nil {
				fmt.Println(err)
			}
			continue
		}
	}
}

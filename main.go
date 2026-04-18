package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/matialvarez7/pokedexcli/internal/pokeapi"
)

func main() {
	timeout := 5 * time.Second
	cacheInterval := 5 * time.Minute
	cfg := &config{
		pokeapiClient: pokeapi.NewClient(timeout, cacheInterval),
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
		selectedCommand, ok := getCommands()[input]
		if !ok {
			fmt.Println("Unknown command")
			continue
		} else {
			err := selectedCommand.callback(cfg)
			if err != nil {
				fmt.Println(err)
			}
			continue
		}
	}
}

package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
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
			err := selectedCommand.callback()
			if err != nil {
				fmt.Println(err)
			}
			continue
		}
	}
}

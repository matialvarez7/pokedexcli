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
		cleanInput := cleanInput(input)
		fmt.Printf("Your command was: %s\n", cleanInput[0])
	}
}

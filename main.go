package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex> ")
		if !scanner.Scan() {
			break
		}
		raw := scanner.Text()
		cleanedInput := cleanInput(raw)
		if len(cleanedInput) == 0 {
			continue
		}
		command := cleanedInput[0]
		fmt.Printf("Your command was: %s\n", command)

	}
}

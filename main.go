package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"pokedex/internal/pokeapi"
	"pokedex/internal/pokecache"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	cache := pokecache.NewCache(time.Minute * 5)

	config := &pokeapi.Config{
		Next:  "https://pokeapi.co/api/v2/location-area?offset=0&limit=20",
		Cache: cache,
	}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		if err := scanner.Err(); err != nil {
			fmt.Printf("could not read input %s", err)
			os.Exit(1)
		}

		words := cleanInput(input)
		if len(words) == 0 {
			continue
		}

		parameter := ""
		commandName := words[0]
		if len(words) == 2 {
			parameter = words[1]
		}

		command, exists := getCommands()[commandName]
		if exists {
			err := command.callback(config, parameter)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("Unknown command")
			continue
		}
	}
}

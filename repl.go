package main

import (
	"fmt"
	"os"
	"strings"

	"pokedex/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(config *pokeapi.Config, params ...string) error
}

func cleanInput(text string) []string {
	text = strings.TrimSpace(text)
	text = strings.ToLower(text)
	return strings.Fields(text)
}

func commandExit(config *pokeapi.Config, _ ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *pokeapi.Config, _ ...string) error {
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for c, v := range getCommands() {
		fmt.Printf("%s: %s\n", c, v.description)
	}
	fmt.Println()

	return nil
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Display the next 20 areas on the map",
			callback:    pokeapi.GetAreasNext,
		},
		"mapb": {
			name:        "mapb",
			description: "Display the previous 20 areas on the map",
			callback:    pokeapi.GetAreasPrev,
		},
		"explore": {
			name:        "explore",
			description: "Display pokemon in an area",
			callback:    pokeapi.GetAreaPokemon,
		},
		"catch": {
			name:        "catch",
			description: "Catches a pokemon",
			callback:    pokeapi.CatchPokemon,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a pokemon from the pokedex",
			callback:    pokeapi.InspectPokemon,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Inspect the pokedex",
			callback:    pokeapi.InspectPokedex,
		},
	}
}

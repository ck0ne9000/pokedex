package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"

	"pokedex/internal/pokecache"
)

type Config struct {
	Next     string
	Previous string
	Cache    *pokecache.Cache
}

type Result struct {
	Name string `json:"name"`
}

type AreasResponse struct {
	Next     string   `json:"next"`
	Previous string   `json:"previous"`
	Results  []Result `json:"results"`
}

type AreaResponse struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type Pokemon struct {
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Name           string `json:"name"`
	PastAbilities  []struct {
		Abilities []struct {
			Ability  any  `json:"ability"`
			IsHidden bool `json:"is_hidden"`
			Slot     int  `json:"slot"`
		} `json:"abilities"`
		Generation struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"generation"`
	} `json:"past_abilities"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	PTypes []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
	Weight int `json:"weight"`
}

var pokedex map[string]Pokemon

func GetAreasNext(config *Config, _ ...string) error {
	if config.Next == "" {
		fmt.Println("you're on the last page")
		return nil
	}

	body, err := getCache(config.Cache, config.Next)
	if err != nil {
		return err
	}

	var areaResp AreasResponse
	if err := json.Unmarshal(body, &areaResp); err != nil {
		return err
	}

	for _, a := range areaResp.Results {
		fmt.Println(a.Name)
	}

	config.Next = areaResp.Next
	config.Previous = areaResp.Previous

	return nil
}

func GetAreasPrev(config *Config, _ ...string) error {
	if config.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	body, err := getCache(config.Cache, config.Previous)
	if err != nil {
		return err
	}

	var areaResp AreasResponse
	if err := json.Unmarshal(body, &areaResp); err != nil {
		return err
	}

	for _, a := range areaResp.Results {
		fmt.Println(a.Name)
	}

	config.Next = areaResp.Next
	config.Previous = areaResp.Previous

	return nil
}

func GetAreaPokemon(config *Config, params ...string) error {
	area := params[0]
	body, err := getCache(config.Cache, fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s/", area))
	if err != nil {
		return err
	}

	var areaResp AreaResponse
	if err := json.Unmarshal(body, &areaResp); err != nil {
		return err
	}

	for _, a := range areaResp.PokemonEncounters {
		fmt.Println(a.Pokemon.Name)
	}

	return nil
}

func CatchPokemon(config *Config, params ...string) error {
	pokemonName := params[0]
	body, err := getCache(config.Cache, fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s/", pokemonName))

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	if err != nil {
		return err
	}

	var pokemon Pokemon
	if err := json.Unmarshal(body, &pokemon); err != nil {
		return err
	}

	chance := rand.Intn(700)

	if chance < pokemon.BaseExperience {
		fmt.Printf("%s escaped!\n", pokemonName)
		return nil
	}

	fmt.Printf("%s was caught!\n", pokemonName)

	if pokedex == nil {
		pokedex = make(map[string]Pokemon)
	}
	pokedex[pokemon.Name] = pokemon

	return nil
}

func InspectPokemon(config *Config, params ...string) error {
	pokemonName := params[0]

	if pokedex == nil {
		fmt.Println("No Pokemon caught yet!")
		return nil
	}

	pokemon, found := pokedex[pokemonName]
	if !found {
		fmt.Printf("%s not yet caught!\n", pokemonName)
		return nil
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf(" - %s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, ptype := range pokemon.PTypes {
		fmt.Printf(" - %s\n", ptype.Type.Name)
	}

	return nil
}

func InspectPokedex(config *Config, params ...string) error {
	if len(pokedex) == 0 {
		fmt.Println("No Pokemon caught yet!")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for pokemonName := range pokedex {
		fmt.Printf(" - %s\n", pokemonName)
	}

	return nil
}

func getCache(cache *pokecache.Cache, url string) ([]byte, error) {
	cacheRes, ok := cache.Get(url)
	if ok {
		return cacheRes, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	cache.Add(url, body)

	return body, nil
}

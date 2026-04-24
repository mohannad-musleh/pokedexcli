package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/mohannad-musleh/pokedexcli/internal/pokecache"
)

const POKEAPI_BASE_URL = "https://pokeapi.co/api/v2"

func startRepl() {
	cache := pokecache.NewCache(15 * time.Second)
	conf := &config{
		Next:           new(POKEAPI_BASE_URL + "/location-area/?limit=20"),
		Previous:       nil,
		cache:          &cache,
		caughtPokemons: make(map[string]Pokemon, 0),
	}

	reader := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		reader.Scan()

		words := cleanInput(reader.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]

		command, exists := getCommands()[commandName]
		if exists {
			conf.commandArgs = words[1:]
			err := command.callback(conf)
			if err != nil {
				fmt.Println(err)
			}
			conf.commandArgs = nil
			continue
		} else {
			fmt.Println("Unknown command")
			continue
		}
	}
}

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)
	return words
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	Next           *string
	Previous       *string
	cache          *pokecache.Cache
	commandArgs    []string
	caughtPokemons map[string]Pokemon
}

type locationArea struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type locationAreaResponse struct {
	Count    int            `json:"count"`
	Next     *string        `json:"next"`
	Previous *string        `json:"previous"`
	Results  []locationArea `json:"results"`
}

type LocationAreaDetailsResponse struct {
	ID                int    `json:"id"`
	Name              string `json:"name"`
	GameIndex         int    `json:"game_index"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type Pokemon struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	IsDefault      bool   `json:"is_default"`
	Order          int    `json:"order"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
}

func commandExit(_ *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(_ *config) error {
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println()
	return nil
}

func commandMap(conf *config) error {
	if conf.Next == nil {
		return fmt.Errorf("you're on the last page")
	}

	var data []byte

	if cachedData, exists := conf.cache.Get(*conf.Next); exists {
		data = cachedData
	} else {
		res, err := http.Get(*conf.Next)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		bodyBytes, err := io.ReadAll(res.Body)
		if err != nil {
			return err
		}

		conf.cache.Add(*conf.Next, bodyBytes)
		data = bodyBytes
	}

	var response locationAreaResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return err
	}

	conf.Next = response.Next
	conf.Previous = response.Previous

	for _, loc := range response.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func commandMapBack(conf *config) error {
	if conf.Previous == nil {
		return fmt.Errorf("you're on the first page")
	}

	var data []byte

	if cachedData, exists := conf.cache.Get(*conf.Previous); exists {
		data = cachedData
	} else {
		res, err := http.Get(*conf.Previous)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		bodyBytes, err := io.ReadAll(res.Body)
		if err != nil {
			return err
		}

		conf.cache.Add(*conf.Previous, bodyBytes)
		data = bodyBytes

	}

	var response locationAreaResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return err
	}

	conf.Next = response.Next
	conf.Previous = response.Previous

	for _, loc := range response.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func commandExplore(conf *config) error {
	if len(conf.commandArgs) != 1 {
		return fmt.Errorf("explore command needs one argument, the location area name.")
	}

	locationAreaName := conf.commandArgs[0]

	fullUrl := fmt.Sprintf("%s/location-area/%s", POKEAPI_BASE_URL, locationAreaName)

	var data []byte
	if cachedData, exists := conf.cache.Get(fullUrl); exists {
		data = cachedData
	} else {
		res, err := http.Get(fullUrl)
		if err != nil {
			return err
		}

		defer res.Body.Close()

		bodyBytes, err := io.ReadAll(res.Body)
		if err != nil {
			return err
		}

		conf.cache.Add(fullUrl, bodyBytes)
		data = bodyBytes
	}

	var response LocationAreaDetailsResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return err
	}

	for _, pe := range response.PokemonEncounters {
		fmt.Println(pe.Pokemon.Name)
	}

	return nil
}

func commandCatch(conf *config) error {
	if len(conf.commandArgs) != 1 {
		return fmt.Errorf("catch command needs one argument, the pokemon name.")
	}

	pokemonName := conf.commandArgs[0]

	fullUrl := fmt.Sprintf("%s/pokemon/%s", POKEAPI_BASE_URL, pokemonName)

	var data []byte

	if cachedData, exists := conf.cache.Get(fullUrl); exists {
		data = cachedData
	} else {
		res, err := http.Get(fullUrl)
		if err != nil {
			return err
		}

		defer res.Body.Close()

		bodyBytes, err := io.ReadAll(res.Body)
		if err != nil {
			return err
		}

		conf.cache.Add(fullUrl, bodyBytes)
		data = bodyBytes
	}

	var pokemon Pokemon
	if err := json.Unmarshal(data, &pokemon); err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)

	if rand.Intn(pokemon.BaseExperience*2) > pokemon.BaseExperience {
		conf.caughtPokemons[pokemon.Name] = pokemon
		fmt.Printf("%s was caught!\n", pokemon.Name)
		fmt.Println("You may now inspect it with the inspect command.")
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}

	return nil
}

func commandInspect(conf *config) error {
	if len(conf.commandArgs) != 1 {
		return fmt.Errorf("catch command needs one argument, the pokemon name.")
	}

	if pokemon, ok := conf.caughtPokemons[conf.commandArgs[0]]; ok {
		fmt.Printf("Name: %s\n", pokemon.Name)
		fmt.Printf("Height: %d\n", pokemon.Height)
		fmt.Printf("Weight: %d\n", pokemon.Weight)
		fmt.Println("Stats:")
		for _, s := range pokemon.Stats {
			fmt.Printf("  -%s: %d\n", s.Stat.Name, s.BaseStat)
		}

		fmt.Println("Types:")
		for _, t := range pokemon.Types {
			fmt.Printf("  - %s\n", t.Type.Name)
		}
	} else {
		return fmt.Errorf("you have not caught that pokemon")
	}

	return nil
}

func commandPokedex(conf *config) error {
	if len(conf.caughtPokemons) < 1 {
		return fmt.Errorf("Your pokedex is empty, use catch command to \"catch\" some pokemons")
	}

	fmt.Println("Your Pokedex:")
	for _, pokemon := range conf.caughtPokemons {
		fmt.Printf(" - %s\n", pokemon.Name)
	}

	return nil
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"map": {
			name:        "map",
			description: "Display a next chunk of map areas' names",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display a previous chunk of map areas' names",
			callback:    commandMapBack,
		},
		"explore": {
			name:        "explore",
			description: "Get list of pokemons in a location area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a pokemon by its name",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "pokedex a pokemon",
			callback:    commandPokedex,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
	}
}

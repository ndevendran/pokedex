package main

import (
	"fmt"
	"bufio"
	"os"
	"net/http"
	"io"
	"encoding/json"
	"time"
	"github.com/ndevendran/pokedex/internal/pokecache"
	"math/rand"
)

type Config struct {
	Next string
	Previous string
}

type Location struct {
	Name string `json:"name"`
	Url string `json:"url"`
}

type LocResponse struct {
	Count int `json:"count"`
	Next string `json:"next"`
	Previous string `json:"previous"`
	Results []Location `json:"results"`
}

type CliCommand struct {
        Name string
        Description string
        Callback func() error
	Config Config
	Params string
}

type PokemonStats struct {
	BaseExperience int `json:"base_experience"`
	Height int `json:"height"`
	Weight int `json:"weight"`
	Stats []BattleStats `json:"stats"`
}

type StatLabel struct {
	Name string `json:"name"`
	URL string `json:"url"`
}

type BattleStats struct {
	BaseStat int `json:"base_stat"`
	Label StatLabel `json:"stat"`
}

type Pokemon struct {
	Name string `json:"name"`
	URL string `json:"url"`
	Stats PokemonStats
}

type PokemonDetails struct {
	Details Pokemon `json:"pokemon"`
}

type PokemonEncounters struct {
	Encounters []PokemonDetails `json:"pokemon_encounters"`
}

var commands map[string]CliCommand
var store pokecache.Cache
var pokedex map[string]Pokemon



func commandExit() error  {
        fmt.Println("Closing the Pokedex... Goodbye!")
        defer os.Exit(0)
	return nil
}

func commandHelp() error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, value := range commands {
		fmt.Printf("%s: %s\n", value.Name, value.Description)
	}
	return nil
}

func commandMap() error {
	var baseURL string

	if commands["map"].Config.Next == "" {
		baseURL = "https://pokeapi.co/api/v2/location-area/"
	} else {
		baseURL = commands["map"].Config.Next
	}

	body, exists := store.Get(baseURL)
	
	if exists {
		// don't make a get request
		fmt.Println("Using pokecache...")
	} else {
		fmt.Println("Not in cache. Fetching...")
		res, err := http.Get(baseURL)
		if err != nil {
			return err
		}
		body, err = io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			return err
		}
		store.Add(baseURL, body)
	}

	var locResponse LocResponse
	err := json.Unmarshal(body, &locResponse)
	if err != nil {
		return err
	}

	cmd := commands["map"]
	cmd.Config.Next = locResponse.Next
	cmd.Config.Previous = locResponse.Previous
	commands["map"] = cmd
	for i := 0; i < len(locResponse.Results); i++ {
		fmt.Println(locResponse.Results[i].Name)
	}
	return nil
}

func commandMapB() error {
	var baseURL string
	if commands["map"].Config.Previous == ""{
		fmt.Println("You're on the first page")
		return nil
	}

	baseURL = commands["map"].Config.Previous
	body, exists := store.Get(baseURL)

	if exists {
		fmt.Println("Using pokecache...")
	} else {
		res, err := http.Get(baseURL)
		if err != nil {
			return err
		}

		body, err = io.ReadAll(res.Body)

		defer res.Body.Close()
		if err != nil {
			return err
		}
		store.Add(baseURL, body)
	}

	var locResponse LocResponse
	err := json.Unmarshal(body, &locResponse)
	if err != nil {
		return err
	}

	cmd := commands["map"]
	cmd.Config.Next = locResponse.Next
	cmd.Config.Previous = locResponse.Previous
	commands["map"] = cmd
	for i := 0; i < len(locResponse.Results); i++ {
		fmt.Println(locResponse.Results[i].Name)
	}
	
	return nil

}

func commandExplore() error {
	baseURL := "https://pokeapi.co/api/v2/location-area/" + commands["explore"].Params + "/"
	body, exists := store.Get(baseURL)
	
	fmt.Println(baseURL)
	
	if exists {
		fmt.Println("Using pokecache...")
	} else {
		fmt.Println("Fetching...")
		res, err := http.Get(baseURL)
		if err != nil {
			return err
		}

		body, err = io.ReadAll(res.Body)
		

		defer res.Body.Close()
		if err != nil {
			return err
		}
		store.Add(baseURL, body)
	}

	var pokemonEncounters PokemonEncounters
	err := json.Unmarshal(body, &pokemonEncounters)
	if err != nil {
		return err
	}
	
	for i := 0; i < len(pokemonEncounters.Encounters); i++ {
		fmt.Println(pokemonEncounters.Encounters[i].Details.Name)
	}
	
	return nil
}

func commandCatch() error {
	pokemon := commands["catch"].Params
	baseURL := "https://pokeapi.co/api/v2/pokemon/" + pokemon + "/"
	body, exists := store.Get(baseURL)
	if exists {
		fmt.Println("Using pokecache...")
	} else {
		fmt.Println("Fetching...")
		res, err := http.Get(baseURL)
		if err != nil {
			return err
		}

		body, err = io.ReadAll(res.Body)
		

		defer res.Body.Close()
		if err != nil {
			return err
		}
		store.Add(baseURL, body)
	}
	
	var pokemonStats PokemonStats
	err := json.Unmarshal(body, &pokemonStats)
		if err != nil {
		return err
	}
	
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon)
	result := rand.Intn(300)
	if(result > pokemonStats.BaseExperience){
		pokedex[pokemon] = Pokemon{
			Name: pokemon,
			URL: baseURL,
			Stats: pokemonStats,
		}
		fmt.Printf("%s was caught!\n", pokemon)
	} else {
		fmt.Printf("%s escaped!\n", pokemon)
	}
	
	fmt.Println(pokedex)
	return nil
}

func commandInspect() error {
	pokemon := commands["inspect"].Params
	result, exists := pokedex[pokemon]
	if !exists {
		fmt.Println("You don't have that Pokemon")
		return nil
	}
	
	fmt.Printf("Name: %s\n", result.Name)
	fmt.Printf("Height: %v\n", result.Stats.Height)
	fmt.Printf("Weight: %v\n", result.Stats.Weight)
	for i := 0; i < len(result.Stats.Stats); i++ {
		battleStat := result.Stats.Stats[i]
		fmt.Printf("%v: %v\n", battleStat.Label.Name, battleStat.BaseStat)
	}
	return nil
}

func commandPokedex() error {
	fmt.Println("Your Pokedex:")
	for pokemon, _ := range pokedex {
		fmt.Printf("- %v\n", pokemon)
	}
	
	return nil
}


func main(){
	pokedex = map[string]Pokemon{}
	commands = map[string]CliCommand{
		"help": {
                        Name: "help",
                        Description: "Displays a help message",
                        Callback: commandHelp,
			Config: Config{ Next: "", Previous: "",},
			Params: "",
                },
        	"exit": {
                	Name: "exit",
                	Description: "Exit the Pokedex",
                	Callback: commandExit,
			Config: Config{ Next: "", Previous: "",},
        	},
		"map": {
			Name: "map",
			Description: "Get the next 20 locations",
			Callback: commandMap,
			Config: Config{  Next: "", Previous: "",},
		},
		"mapb": {
			Name: "mapb",
			Description: "Get the previous 20 locations",
			Callback: commandMapB,
			Config: Config{ Next: "", Previous: "",},
		},
		"explore": {
			Name: "explore",
			Description: "Explore a chosen area",
			Callback: commandExplore,
			Config: Config{ Next: "", Previous: "",},
		},
		"catch": {
			Name: "catch",
			Description: "Catch a pokemon",
			Callback: commandCatch,
			Config: Config{ Next: "", Previous: "",},
		},
		"inspect": {
			Name: "inspect",
			Description: "Inspect a pokemon",
			Callback: commandInspect,
			Config: Config{ Next: "", Previous: "",},
		},
		"pokedex": {
			Name: "pokedex",
			Description: "See what pokemon you've caught",
			Callback: commandPokedex,
			Config: Config{Next: "", Previous: "",},
		},
	}

	store = pokecache.NewCache(10*time.Minute)

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		inputString := CleanInput(scanner.Text())
		command, err := commands[inputString[0]]
		if len(inputString) > 1 {
			command.Params = inputString[1]
			commands[inputString[0]] = command		
		}

		if err != true {
			//do nothing
		} else {
			command.Callback()
		}
	}
}



package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type shallowLocations struct {
	Count    int                  `json:"count"`
	Next     string               `json:"next"`
	Previous string               `json:"previous"`
	Results  []locationAreaResult `json:"results"`
}
type locationAreaResult struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

const locationAreaEndpoint = "https://pokeapi.co/api/v2/location-area/"

func fetchLocationAreas(url string) (shallowLocations, error) {
	if url == "" {
		url = locationAreaEndpoint
	}

	resp, err := http.Get(url)
	if err != nil {
		return shallowLocations{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return shallowLocations{}, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return shallowLocations{}, err
	}

	var apiResponse shallowLocations
	if err := json.Unmarshal(body, &apiResponse); err != nil {
		return shallowLocations{}, err
	}

	return apiResponse, nil
}

func commandMapForward(cfg *config) error {
	if cfg.Next == "" && cfg.Previous != "" {
		fmt.Print("you are on the last page")
		return nil
	}
	apiResponse, err := fetchLocationAreas(cfg.Next)
	if err != nil {
		return err
	}

	for _, area := range apiResponse.Results {
		fmt.Println(area.Name)
	}

	cfg.Next = apiResponse.Next
	cfg.Previous = apiResponse.Previous

	return nil
}

func commandMapBack(cfg *config) error {
	if cfg.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	apiResponse, err := fetchLocationAreas(cfg.Previous)
	if err != nil {
		return err
	}

	for _, area := range apiResponse.Results {
		fmt.Println(area.Name)
	}
	cfg.Next = apiResponse.Next
	cfg.Previous = apiResponse.Previous
	return nil
}

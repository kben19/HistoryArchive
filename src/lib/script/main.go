package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"math/rand"
	"os"
)

// GeoJSON structures to match standard political map outputs
type FeatureCollection struct {
	Type     string    `json:"type"`
	Features []Feature `json:"features"`
}

type Feature struct {
	Type       string                 `json:"type"`
	Properties map[string]interface{} `json:"properties"`
	Geometry   interface{}            `json:"geometry"`
}

// Generates a stable hex color based on a seed (the gwcode)
func generateColor(code interface{}) string {
	var seed int64
	switch v := code.(type) {
	case float64:
		seed = int64(v)
	case int:
		seed = int64(v)
	case string:
		// Convert string to a simple hash for seeding
		for _, r := range v {
			seed += int64(r)
		}
	default:
		seed = rand.Int63()
	}

	r := rand.New(rand.NewSource(seed))
	return fmt.Sprintf("#%06x", r.Intn(0xffffff))
}

func main() {
	// 1. Load the file
	inputFile := "map.json"
	outputFile := "political_map_updated.json"

	jsonFile, err := os.Open(inputFile)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer jsonFile.Close()

	byteValue, _ := ioutil.ReadAll(jsonFile)

	var geojson FeatureCollection
	err = json.Unmarshal(byteValue, &geojson)
	if err != nil {
		fmt.Printf("Error parsing JSON: %v\n", err)
		return
	}

	fmt.Printf("Processing %d features...\n", len(geojson.Features))

	// 2. Iterate and add gwcolor
	for i := range geojson.Features {
		props := geojson.Features[i].Properties

		// Look for end year and update it into 2026
		if endYear, ok := props["gweyear"]; ok && endYear == float64(2019) {
			props["gweyear"] = float64(2026)
		}

		// Add country rank based on area size
		rank := 3
		areaVal, ok := props["area"].(float64)
		if ok {
			rank = getRank(areaVal)
		}
		props["cntry_rank"] = rank

		// Look for gwcode in properties
		if gwcode, ok := props["gwcode"]; ok {
			props["gwcolor"] = generateColor(gwcode)
		} else {
			// Fallback if gwcode is missing for a feature
			props["gwcolor"] = "#cccccc"
		}
	}

	// 3. Save the result
	updatedJSON, _ := json.MarshalIndent(geojson, "", "  ")
	err = ioutil.WriteFile(outputFile, updatedJSON, 0644)
	if err != nil {
		fmt.Printf("Error writing file: %v\n", err)
		return
	}

	fmt.Println("Success! Updated file saved as political_map_updated.json")
}

func getRank(area float64) int {
	if area > 500000 {
		return 1
	} else if area > 50000 {
		return 2
	}
	return 3
}

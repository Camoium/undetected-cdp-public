package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"reflect"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run compare_fingerprints.go <file1.json> <file2.json>")
		os.Exit(1)
	}

	file1 := os.Args[1]
	file2 := os.Args[2]

	// Read both JSON files
	data1, err := readJSONFile(file1)
	if err != nil {
		log.Fatalf("Error reading %s: %v", file1, err)
	}

	data2, err := readJSONFile(file2)
	if err != nil {
		log.Fatalf("Error reading %s: %v", file2, err)
	}

	// Compare the JSON data
	fmt.Println("=== FINGERPRINT COMPARISON REPORT ===")
	fmt.Println()
	mismatches := compareJSON(data1, data2, "")

	if len(mismatches) == 0 {
		fmt.Println("✓ No mismatches found - JSON files are identical")
	} else {
		fmt.Printf("Found %d mismatch(es):\n\n", len(mismatches))
		for i, mismatch := range mismatches {
			fmt.Printf("%d. Path: %s\n", i+1, mismatch.Path)
			fmt.Printf("   File 1: %v\n", formatValue(mismatch.Value1))
			fmt.Printf("   File 2: %v\n", formatValue(mismatch.Value2))
			fmt.Println()
		}
	}
}

type Mismatch struct {
	Path   string
	Value1 interface{}
	Value2 interface{}
}

func readJSONFile(filename string) (map[string]interface{}, error) {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	err = json.Unmarshal(data, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func compareJSON(obj1, obj2 interface{}, path string) []Mismatch {
	var mismatches []Mismatch

	// If types are different, it's a mismatch
	if reflect.TypeOf(obj1) != reflect.TypeOf(obj2) {
		mismatches = append(mismatches, Mismatch{
			Path:   path,
			Value1: obj1,
			Value2: obj2,
		})
		return mismatches
	}

	switch v1 := obj1.(type) {
	case map[string]interface{}:
		v2 := obj2.(map[string]interface{})

		// Check for keys in obj1 that are missing or different in obj2
		for key, value1 := range v1 {
			newPath := buildPath(path, key)
			if value2, exists := v2[key]; exists {
				mismatches = append(mismatches, compareJSON(value1, value2, newPath)...)
			} else {
				mismatches = append(mismatches, Mismatch{
					Path:   newPath,
					Value1: value1,
					Value2: nil,
				})
			}
		}

		// Check for keys in obj2 that are missing in obj1
		for key, value2 := range v2 {
			if _, exists := v1[key]; !exists {
				newPath := buildPath(path, key)
				mismatches = append(mismatches, Mismatch{
					Path:   newPath,
					Value1: nil,
					Value2: value2,
				})
			}
		}

	case []interface{}:
		v2 := obj2.([]interface{})

		// Compare array lengths
		if len(v1) != len(v2) {
			mismatches = append(mismatches, Mismatch{
				Path:   path + " (array length)",
				Value1: len(v1),
				Value2: len(v2),
			})
		}

		// Compare array elements
		maxLen := len(v1)
		if len(v2) > maxLen {
			maxLen = len(v2)
		}

		for i := 0; i < maxLen; i++ {
			newPath := fmt.Sprintf("%s[%d]", path, i)
			if i < len(v1) && i < len(v2) {
				mismatches = append(mismatches, compareJSON(v1[i], v2[i], newPath)...)
			} else if i >= len(v1) {
				mismatches = append(mismatches, Mismatch{
					Path:   newPath,
					Value1: nil,
					Value2: v2[i],
				})
			} else {
				mismatches = append(mismatches, Mismatch{
					Path:   newPath,
					Value1: v1[i],
					Value2: nil,
				})
			}
		}

	default:
		// Compare primitive values
		if !reflect.DeepEqual(obj1, obj2) {
			mismatches = append(mismatches, Mismatch{
				Path:   path,
				Value1: obj1,
				Value2: obj2,
			})
		}
	}

	return mismatches
}

func buildPath(parent, key string) string {
	if parent == "" {
		return key
	}
	return parent + "." + key
}

func formatValue(value interface{}) string {
	if value == nil {
		return "<missing>"
	}

	switch v := value.(type) {
	case string:
		if len(v) > 100 {
			return fmt.Sprintf("\"%s...\" (truncated)", v[:100])
		}
		return fmt.Sprintf("\"%s\"", v)
	case map[string]interface{}, []interface{}:
		jsonBytes, err := json.MarshalIndent(v, "   ", "  ")
		if err != nil {
			return fmt.Sprintf("%v", v)
		}
		jsonStr := string(jsonBytes)
		if len(jsonStr) > 200 {
			lines := strings.Split(jsonStr, "\n")
			if len(lines) > 5 {
				return strings.Join(lines[:5], "\n") + "\n   ... (truncated)"
			}
		}
		return jsonStr
	default:
		return fmt.Sprintf("%v", v)
	}
}

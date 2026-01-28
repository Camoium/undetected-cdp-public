package cdp

import (
	"encoding/json"
	"os"
)

func saveToFile(data map[string]interface{}, filename string) error {
	file, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, file, 0644)
}

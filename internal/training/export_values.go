package training

import (
	"os"
	"encoding/json"
	"fmt"
)

func ExportValues(values ThetaValues) error {

	jsonValues, err := json.Marshal(values)
	if err != nil {
		fmt.Println("Error while converting data to JSON")
		return err
	}
	return os.WriteFile("saved_models/theta.json", jsonValues, 0644)
}

package predict

import (
	"os"
	"encoding/json"
)

func GetTrainingValues() (TrainingValues, error) {

	byteValue, err := os.ReadFile("saved_models/theta.json")
	if err != nil {
		return TrainingValues{}, err
	}

	var trainingValues TrainingValues
	if err := json.Unmarshal(byteValue, &trainingValues); err != nil {
		return TrainingValues{}, err
	}
	return trainingValues, nil
}

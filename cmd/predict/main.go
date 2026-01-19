package main

import (
	"gitlab.com/thchdev-group/42cursus-ft_linear_regression/internal/predict"
	"fmt"
)

func main() {

	input := 0.0

	valuesFromTraining, err := predict.GetTrainingValues()
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	input, err = predict.GetInput(valuesFromTraining)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	estimatedPrice := predict.EstimatePrice(input, valuesFromTraining)
	fmt.Println("The estimated price for your car is:", int(estimatedPrice))
}

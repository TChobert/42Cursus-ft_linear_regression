package main

import (
	"gitlab.com/thchdev-group/42cursus-ft_linear_regression/internal/predict"
	"gitlab.com/thchdev-group/42cursus-ft_linear_regression/internal/data"
	"fmt"
	"math"
)

func main() {

	rawData, err := data.OpenFile("data.csv")
	if err != nil {
		fmt.Println("Error while opening CSV file", err)
		return
	}
	parsedData, err := data.ParseRawData(rawData)
	if err != nil {
		fmt.Println("Error while parsing values from CSV file", err)
		return
	}
	valuesFromTraining, err := predict.GetTrainingValues()
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	totalError := 0.0
	for i, mileage := range parsedData.Mileages {

		realPrice := parsedData.Prices[i]
		estimatePrice := predict.EstimatePrice(mileage, valuesFromTraining)

		errorRate := estimatePrice - realPrice
		absError := math.Abs(errorRate)
		totalError += absError
	}
	mae := totalError / float64(len(parsedData.Mileages))
	fmt.Println("Mean Absolute Error:", int(mae))
}

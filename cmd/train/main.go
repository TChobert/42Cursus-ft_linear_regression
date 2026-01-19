package main

import (
	"fmt"
	"gitlab.com/thchdev-group/42cursus-ft_linear_regression/internal/data"
	"gitlab.com/thchdev-group/42cursus-ft_linear_regression/internal/training"
)

func main() {

	rawValues, err := data.OpenFile("data.csv")
	if err != nil {
		fmt.Println("Error while loading features from CSV file: ", err)
		return
	}
	parsedDataSet, err := data.ParseRawData(rawValues)
	if err != nil {
		fmt.Println("Error while parsing the given data set: ", err)
		return
	}
	thetaValues, err := training.Train(parsedDataSet)
	if err != nil {
		fmt.Println("Critical error while model training: ", err)
		return
	}
	err = training.ExportValues(thetaValues)
	if err != nil {
		fmt.Println("Critical error while exporting training values to JSON: ", err)
		return
	}
	if err := training.ExportLine(thetaValues); err != nil {
		fmt.Println("Error while exporting regression line:", err)
	}
}

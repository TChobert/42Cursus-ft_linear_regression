package data

import (
	"fmt"
	"strconv"
)

func ParseRawData(data []RawValues) (DataSet, error) {

	mileages := make([]float64, 0, len(data))
	prices := make([]float64, 0, len(data))

	for _, row:= range data {
		mileage, err := convertStringToFloat(row.Mileage)
		if (err != nil) {
			return DataSet{}, err
		}
		price, err := convertStringToFloat(row.Price)
		if (err != nil) {
			return DataSet{}, err
		}

		mileages = append(mileages, mileage)
		prices = append(prices, price)
	}
	result := DataSet {
		Mileages : mileages,
		Prices : prices,
	}
	return result, nil
}

func convertStringToFloat(value string) (float64, error) {

	float, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("cannot convert %q to float64: %v", value, err)
	}
	return float, nil
}

package training

import (
	"gitlab.com/thchdev-group/42cursus-ft_linear_regression/internal/data"
	"fmt"
)

func Train(dataSet data.DataSet) (ThetaValues, error) {

	theta0 := 0.0
	theta1 := 0.0
	const learningRate = 0.7
	const iterations = 100
	m := len(dataSet.Mileages)
	if m == 0 {
		return ThetaValues{}, fmt.Errorf("dataset is empty")
	}

	maxMileage := getMaxMileage(dataSet, m)
	for i := 0; i < iterations; i++ {

		tmpTheta0 := 0.0
		tmpTheta1 := 0.0
		errorTheta0 := 0.0
		errorTheta1 := 0.0

		for j := 0; j < m; j++ {

			x := dataSet.Mileages[j] / maxMileage
			estimatePrice := theta0 + (theta1 * x)
			errorTheta0 += (estimatePrice - dataSet.Prices[j])
			errorTheta1 += (estimatePrice - dataSet.Prices[j]) * x
		}
		tmpTheta0 = learningRate * (errorTheta0 / float64(m))
		tmpTheta1 = learningRate * (errorTheta1 / float64(m))
		theta0 = theta0 - tmpTheta0
		theta1 = theta1 - tmpTheta1
	}

	values := ThetaValues {
		Theta0: theta0,
		Theta1: theta1,
		MaxValue: maxMileage,
	}
	return values, nil
}

func getMaxMileage(dataSet data.DataSet, setSize int) (float64) {

	max := 0.0

	for i := 0; i < setSize; i++ {

		if dataSet.Mileages[i] > max {
			max = dataSet.Mileages[i]
		}
	}
	return max
}

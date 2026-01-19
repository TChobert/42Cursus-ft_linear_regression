package predict

func EstimatePrice(mileage float64, values TrainingValues) (float64) {

	x := mileage / values.MaxValue

	estimation := values.Theta0 + (values.Theta1 * x)
	return estimation
}

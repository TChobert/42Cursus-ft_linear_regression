package predict

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func GetInput(values TrainingValues) (float64, error) {

	reader := bufio.NewReader(os.Stdin)
	var mileage float64

	for {
		fmt.Println("Please type a mileage for your car:")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if strings.Contains(input, " ") {
			fmt.Println("Please type only one number.")
			continue
		}

		var err error
		mileage, err = strconv.ParseFloat(input, 64)
		if err != nil {
			fmt.Println("Error. Please type a valid mileage.")
			continue
		}

		if isValidMileage(mileage, values) {
			break
		}
	}

	return mileage, nil
}

func isValidMileage(mileage float64, values TrainingValues) bool {

	if (mileage <= 0) {
		fmt.Println("Please type a valid mileage for your car. Can't be negative or zero")
		return false
	} else if (mileage > values.MaxValue) {
		fmt.Println("Error. Mileage is too high. Please try again.")
		return false
	}
	return true
}

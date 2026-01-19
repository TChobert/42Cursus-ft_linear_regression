package training

import (
	"fmt"
	"os"
)

func ExportLine(theta ThetaValues) error {

	file, err := os.Create("line.csv")
	if err != nil {
		return err
	}
	defer file.Close()

	fmt.Fprintln(file, "km,price")

	//first point : km = 0
	x0 := 0.0
	y0 := theta.Theta0

	//second point : km = maxMileage
	x1 := theta.MaxValue
	y1 := theta.Theta0 + theta.Theta1*1.0

	fmt.Fprintf(file, "%f,%f\n", x0, y0)
	fmt.Fprintf(file, "%f,%f\n", x1, y1)

	return nil
}

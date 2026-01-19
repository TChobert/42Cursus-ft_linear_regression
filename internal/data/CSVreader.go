package data

import (
	"os"
	"fmt"
	"encoding/csv"
	"unicode"
)

func OpenFile(path string) ([]RawValues, error) {

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func () {
		if err := file.Close(); err != nil {
			fmt.Println("Error closing file:", err)
		}
	} ()

	return loadCSVData(file)
}

func loadCSVData(file *os.File) ([]RawValues, error) {

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil{
		return nil, err
	}

	if len(records) == 0 {
		return nil, fmt.Errorf("CSV vide")
	}
	if hasHeader(records[0][0]) {
		records = records[1:]
	}
	var rawData []RawValues
	for _, record := range records {
		currentRow := RawValues{
			Mileage: record[0],
			Price:   record[1],
		}
		rawData = append(rawData, currentRow)
	}
	return rawData, nil
}

func hasHeader(firstLine string) bool {

	if firstLine == "" {
		return false
	}
	r := []rune(firstLine)[0]
	return unicode.IsLetter(r)
}

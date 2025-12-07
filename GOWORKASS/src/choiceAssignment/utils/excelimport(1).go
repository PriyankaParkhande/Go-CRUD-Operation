package utils

import (
	"errors"

	"github.com/xuri/excelize"
)

type Data struct {
	FirstName   string
	LastName    string
	CompanyName string
	Address     string
	City        string
	County      string
	Postal      string
	Phone       string
	Email       string
	Web         string
}

// ParseExcel parses the uploaded Excel file
func ParseExcel(filePath string) ([]Data, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, err
	}

	rows, err := f.GetRows("Sheet1")
	if err != nil {
		return nil, err
	}

	var data []Data
	for i, row := range rows {
		if i == 0 { 
			continue
		}

		if len(row) < 9 {
			return nil, errors.New("invalid file format")
		}

		data = append(data, Data{
			FirstName:   row[0],
			LastName:    row[1],
			CompanyName: row[2],
			Address:     row[3],
			City:        row[4],
			County:      row[5],
			Postal:      row[6],
			Phone:       row[7],
			Email:       row[8],
			Web:         row[9],
		})
	}

	return data, nil
}

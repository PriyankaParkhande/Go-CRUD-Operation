package models

import (
	"database/sql"
	"fmt"
	"choiceAssignment/utils"
)

// InsertData inserts parsed data into MySQL
func InsertData(db *sql.DB, data []utils.Data) error {
	for _, d := range data {
		_, err := db.Exec(`INSERT INTO users 
			(first_name, last_name, company_name, address, city, county, postal, phone, email, web) 
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			d.FirstName, d.LastName, d.CompanyName, d.Address, d.City, d.County, d.Postal, d.Phone, d.Email, d.Web)
		
		if err != nil {
			return fmt.Errorf("failed to insert data: %v", err)
		}
	}
	return nil
}

// FetchAll fetches all records from MySQL
func FetchAll(db *sql.DB) ([]utils.Data, error) {
	rows, err := db.Query(`SELECT first_name, last_name, company_name, address, city, county, postal, phone, email, web FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var data []utils.Data
	for rows.Next() {
		var d utils.Data
		err := rows.Scan(&d.FirstName, &d.LastName, &d.CompanyName, &d.Address, &d.City, &d.County, &d.Postal, &d.Phone, &d.Email, &d.Web)
		if err != nil {
			return nil, err
		}
		data = append(data, d)
	}
	return data, nil
}

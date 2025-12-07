package handlers

import (
	"context"
	"choiceAssignment/config"
	"choiceAssignment/models"
	"choiceAssignment/utils"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// UploadFile handles Excel file upload
func UploadFile(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		utils.SetErrorMessage(c.Writer, fmt.Errorf("file is required"), http.StatusBadRequest)
		return
	}

	// Save the file locally
	filePath := "./uploads/" + file.Filename
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		utils.SetErrorMessage(c.Writer, fmt.Errorf("failed to save file"), http.StatusInternalServerError)
		return
	}

	// Parse the Excel file
	data, err := utils.ParseExcel(filePath)
	if err != nil {
		utils.SetErrorMessage(c.Writer, fmt.Errorf("invalid Excel format"), http.StatusBadRequest)
		return
	}

	// Insert data into MySQL
	db := config.ConnectMySQL()
	defer db.Close()

	if err := models.InsertData(db, data); err != nil {
		utils.SetErrorMessage(c.Writer, fmt.Errorf("failed to insert data into MySQL"), http.StatusInternalServerError)
		return
	}

	// Cache the data in Redis
	rdb := config.ConnectRedis()
	defer rdb.Close()

	ctx := context.TODO()
	for _, d := range data {
		rdb.Set(ctx, fmt.Sprintf("user:%s", d.Email), d, 5*time.Minute)
	}

	c.JSON(http.StatusOK, gin.H{"message": "File uploaded and data saved successfully", "status": "success"})
}
// ViewData fetches all records
func ViewData(c *gin.Context) {
	rdb := config.ConnectRedis()
	defer rdb.Close()

	ctx := context.TODO()

	// Try fetching from Redis
	keys, _ := rdb.Keys(ctx, "user:*").Result()
	var data []utils.Data

	for _, key := range keys {
		var d utils.Data
		err := rdb.Get(ctx, key).Scan(&d)
		if err != nil {
			utils.SetErrorMessage(c.Writer, fmt.Errorf("failed to fetch data from Redis"), http.StatusInternalServerError)
			return
		}
		data = append(data, d)
	}

	// If Redis cache is empty, fetch from MySQL
	if len(data) == 0 {
		db := config.ConnectMySQL()
		defer db.Close()

		dbData, err := models.FetchAll(db)
		if err != nil {
			utils.SetErrorMessage(c.Writer, fmt.Errorf("failed to fetch data from MySQL"), http.StatusInternalServerError)
			return
		}

		data = dbData
	}

	c.JSON(http.StatusOK, gin.H{"data": data, "status": "success"})
}


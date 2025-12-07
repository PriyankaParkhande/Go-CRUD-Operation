package config

import (
	"database/sql"
	"log"
	"time"
	"choiceAssignment/utils"
	"github.com/go-redis/redis/v8"
	_ "github.com/go-sql-driver/mysql"
)

// MySQL Connection
func ConnectMySQL() *sql.DB {
	dsn := "root:root@tcp(localhost:3306)/choice_db"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Error connecting to MySQL: %v", err)
	}
	db.SetMaxOpenConns(utils.MaxConn)
	db.SetConnMaxLifetime(5 * time.Minute)
	return db
}

// Redis Connection
func ConnectRedis() *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	return client
}

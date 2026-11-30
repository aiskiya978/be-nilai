package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	// user root, tanpa password
	dsn := "root:root@tcp(127.0.0.1:3306)/db_nilai?parseTime=true&charset=utf8mb4"

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// konfigurasi connection pool
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// sql.Open belum benar-benar konek, Ping yang mengetes
	if err := db.Ping(); err != nil {
		log.Fatal("cant connect MySQL: ", err)
	}
	log.Println("MySQL connected")

	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})
	r.Run(":8080")
}

package config

import (
	"fmt"
	"gorm.io/gorm"
	"gorm.io/driver/mysql"
	"log"

)

var DB *gorm.DB

func Connect(){
	dsn := "root:ayush@tcp(127.0.0.1:3306)/bankdb?charset=utf8mb4&parseTime=True&loc=Local"
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	fmt.Println("Database connected successfully")
}
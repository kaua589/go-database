package main

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"os"
)

type Category struct {
	ID   int `gorm:"primaryKey"`
	Name string
}

type Product struct {
	ID           int `gorm:"primaryKey"`
	Name         string
	Price        float64
	CategoryID   int
	Category     Category
	SerialNumber SerialNumber
	gorm.Model
}

type SerialNumber struct {
	ID        int `gorm:"primaryKey"`
	Number    string
	ProductID int
}

func main() {
	dsn := os.Getenv("DB_DSN")
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	db.AutoMigrate(&Product{}, &Category{}, &SerialNumber{})

	//create  category
	category := Category{Name: "Eletrônicos"}
	db.Create(&category)

	//create product
	db.Create(&Product{
		Name:       "Mause",
		Price:      3000.00,
		CategoryID: 1,
	})

	//create serial number
	db.Create(&SerialNumber{
		Number:    "123456",
		ProductID: 1,
	})

	var product []Product
	db.Preload("Category").Preload("SerialNumber").Find(&product)
	for _, product := range product {
		fmt.Println(product.Name, product.Category.Name, product.SerialNumber.Number)
	}
}

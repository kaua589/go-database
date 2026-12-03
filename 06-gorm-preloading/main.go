package main

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"os"
)

type Category struct {
	ID       int `gorm:"primaryKey"`
	Name     string
	Products []Product
}

type Product struct {
	ID            int `gorm:"primaryKey"`
	Name          string
	Price         float64
	CategoryID    int
	Category      Category
	SerialNumbers SerialNumber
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
	//category := Category{Name: "Cozinha"}
	//db.Create(&category)

	//create product
	//db.Create(&Product{//
	//	Name: "Panela",
	//	Price: 90.00,
	//	CategoryID: 1,
	//})

	// create serial number
	//db.Create(&SerialNumber{
	//Number: "123456",
	//	ProductID: 1,
	//})

	var categories []Category
	err = db.Model(&Category{}).Preload("Products.SerialNumber").Find(&categories).Error
	if err != nil {
		panic(err)
	}

	for _, category := range categories {
		fmt.Println(category.Name, ":")
		for _, product := range category.Products {
			println(" - ", product.Name, category.Name, "serial number: ", product.SerialNumbers.Number)
		}
	}
}

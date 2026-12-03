package main

import (
	"database/sql"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
)

type Product struct {
	ID    string
	Name  string
	Price float64
}

func NewProduct(name string, price float64) *Product {
	return &Product{
		ID:    uuid.New().String(),
		Name:  name,
		Price: price,
	}
}

func main() {
	db, err := sql.Open("mysql", os.Getenv("DB_DSN"))
	if err != nil {
		panic(err)
	}
	defer db.Close()
	product := NewProduct("Notebook", 1899.90)
	err = insertProduct(db, product)
	if err != nil {
		panic(err)
	}
	product.Price = 100.0
	err = updateProduct(db, product)
	if err != nil {
		panic(err)
	}
	//p, err := selectProduct(db, product.ID)
	// err != nil {
	//	panic(err)
	//}
	//fmt.Printf("Product: %v, possui o preço de %.2f", p.Name, p.Price)
	//products, err := selectAllProducts(db)
	//if err != nil {
	//	panic(err)
	//}
	//for _, p := range products {
	//	fmt.Printf("Product: %v, possui o preço de %.2f\n", p.Name, p.Price)
	//}

}

func insertProduct(db *sql.DB, product *Product) error {
	stmt, err := db.Prepare("INSERT INTO products(id, name, price) VALUES(?, ?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()
	_, err = stmt.Exec(product.ID, product.Name, product.Price)
	if err != nil {
		return err
	}
	return nil
}

func updateProduct(db *sql.DB, product *Product) error {
	stmt, err := db.Prepare("UPDATE products SET name = ?, price = ? WHERE id = ?")
	if err != nil {
		return err
	}
	defer stmt.Close()
	_, err = stmt.Exec(product.Name, product.Price, product.ID)
	if err != nil {
		return err
	}
	return nil
}

//func updateProduct(db *sql.DB, product *Product) error {
//stmt, err := db.Prepare("UPDATE products SET name = ?, price = ? WHERE id = ?")
//if err != nil {
//return err
//}
//defer stmt.Close()
//rows, err := db.Query("SELECT id, name, price FROM products")
//if err != nil {
//	//return nil, err
//}
//defer rows.Close()
//var products []Product
//for rows.Next() {
//var p Product
//	err := rows.Scan(&p.ID, &p.Name, &p.Price)
//	if err != nil {
//		return nil, err
//	}
//	products = append(products, p)
//}
//return products, nil

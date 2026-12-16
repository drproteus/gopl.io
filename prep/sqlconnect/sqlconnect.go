package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

// Product represents a product in the inventory system
type Product struct {
	ID       int64
	Name     string
	Price    float64
	Quantity int
	Category string
}

// ProductStore manages product operations
type ProductStore struct {
	db *sql.DB
}

// NewProductStore creates a new ProductStore with the given database connection
func NewProductStore(db *sql.DB) *ProductStore {
	return &ProductStore{db: db}
}

// InitDB sets up a new SQLite database and creates the products table
func InitDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}
	stmt := `
	CREATE TABLE IF NOT EXISTS products (
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		price NUMERIC NOT NULL,
		quantity INTEGER NOT NULL,
		category TEXT NOT NULL
	)
	`
	if _, err = db.Exec(stmt); err != nil {
		log.Printf("%q: %s\n", err, stmt)
	}
	return db, nil
}

// CreateProduct adds a new product to the database
func (ps *ProductStore) CreateProduct(product *Product) error {
	tx, err := ps.db.Begin()
	stmt, err := tx.Prepare(`
	INSERT INTO products(name, price, quantity, category) values(?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	if _, err = stmt.Exec(
		product.Name,
		product.Price,
		product.Quantity,
		product.Category); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	return nil
}

// GetProduct retrieves a product by ID
func (ps *ProductStore) GetProduct(id int64) (*Product, error) {
	stmt, err := ps.db.Prepare(`
	SELECT id, name, price, quantity, category FROM products WHERE id = ?`)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()
	var product Product
	err = stmt.QueryRow(id).Scan(
		&product.ID,
		&product.Name,
		&product.Price,
		&product.Quantity,
		&product.Category)
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// UpdateProduct updates an existing product
func (ps *ProductStore) UpdateProduct(product *Product) error {
	tx, err := ps.db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`
	UPDATE products SET(name, price, quantity, category)
	= (?, ?, ?, ?)
	WHERE id = ?
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	if _, err = stmt.Exec(
		product.Name,
		product.Price,
		product.Quantity,
		product.Category,
		product.ID); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	return nil
}

// DeleteProduct removes a product by ID
func (ps *ProductStore) DeleteProduct(id int64) error {
	tx, err := ps.db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`DELETE FROM products WHERE id = ?`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	if _, err = stmt.Exec(id); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	return nil
}

// ListProducts returns all products with optional filtering by category
func (ps *ProductStore) ListProducts(category string) ([]*Product, error) {
	products := make([]*Product, 0)
	var rows *sql.Rows
	var err error
	if category != "" {
		rows, err = ps.db.Query(
			`SELECT id, name, category, price, quantity FROM products WHERE category = ?`,
			category)
	} else {
		rows, err = ps.db.Query(`SELECT id, name, category, price, quantity FROM products`)
	}
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		product := Product{}
		err = rows.Scan(
			&product.ID,
			&product.Name,
			&product.Category,
			&product.Price,
			&product.Quantity)
		if err != nil {
			return nil, err
		}
		products = append(products, &product)
	}
	return products, nil
}

// BatchUpdateInventory updates the quantity of multiple products in a single transaction
func (ps *ProductStore) BatchUpdateInventory(updates map[int64]int) error {
	// TODO: Start a transaction
	// TODO: For each product ID in the updates map, update its quantity
	// TODO: If any update fails, roll back the transaction
	// TODO: Otherwise, commit the transaction
	return errors.New("not implemented")
}

func main() {
	// Optional: you can write code here to test your implementation
	db, err := InitDB("./foo.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	ps := ProductStore{db: db}
	err = ps.CreateProduct(&Product{
		ID:       0,
		Price:    10.0,
		Name:     "Widget",
		Category: "Gizmos",
		Quantity: 1,
	})
	if err != nil {
		log.Fatal(err)
	}

	product, _ := ps.GetProduct(2)
	fmt.Println(product.Name)
	fmt.Println(product.ID)

	product.Name = "Gruntmaster 3000"
	ps.UpdateProduct(product)

	err = ps.DeleteProduct(3)
	if err != nil {
		fmt.Println(err)
	}

	products, _ := ps.ListProducts("")
	for _, p := range products {
		fmt.Println(p.ID, p.Name)
	}
}

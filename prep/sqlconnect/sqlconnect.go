package main

import (
	"database/sql"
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
		return nil, err
	}
	return db, nil
}

// CreateProduct adds a new product to the database
func (ps *ProductStore) CreateProduct(product *Product) error {
	stmt, err := ps.db.Prepare(`
	INSERT INTO products(name, price, quantity, category) values(?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	if _, err = stmt.Exec(
		product.Name,
		product.Price,
		product.Quantity,
		product.Category); err != nil {
		return err
	}
	row := ps.db.QueryRow(`SELECT last_insert_rowid()`)
	if err = row.Err(); err != nil {
		return err
	}
	if err = row.Scan(&product.ID); err != nil {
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
	stmt, err := ps.db.Prepare(`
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
	return nil
}

// DeleteProduct removes a product by ID
func (ps *ProductStore) DeleteProduct(id int64) error {
	stmt, err := ps.db.Prepare(`DELETE FROM products WHERE id = ?`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	if _, err = stmt.Exec(id); err != nil {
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
	tx, err := ps.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Commit()
	for id, quantity := range updates {
		row := tx.QueryRow(`SELECT count(*) FROM products WHERE id = ?`, id)
		var c int
		if err = row.Scan(&c); err != nil {
			tx.Rollback()
			return err
		}
		if c < 1 {
			tx.Rollback()
			return fmt.Errorf("id %d not found", c)
		}
		_, err = tx.Query(`UPDATE products SET (quantity) = (?) WHERE id = ?`, quantity, id)
		if err != nil {
			tx.Rollback()
			return err
		}
	}
	return nil
}

func main() {
	// Optional: you can write code here to test your implementation
	db, err := InitDB("./foo.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	ps := ProductStore{db: db}
	p := Product{
		ID:       0,
		Price:    10.0,
		Name:     "Widget",
		Category: "Gizmos",
		Quantity: 1,
	}
	fmt.Println("Initial product ID", p.ID)
	err = ps.CreateProduct(&p)
	fmt.Println("Final product ID", p.ID)
	if err != nil {
		log.Fatal(err)
	}

	product, _ := ps.GetProduct(1)
	fmt.Println(product.Name)
	fmt.Println(product.ID)

	product.Name = "Gruntmaster 3000"
	ps.UpdateProduct(product)

	err = ps.DeleteProduct(2)
	if err != nil {
		fmt.Println(err)
	}

	products, _ := ps.ListProducts("")
	for _, p := range products {
		fmt.Println(p.ID, p.Name, p.Quantity)
	}

	updates := make(map[int64]int)
	updates[1] = 100
	updates[5] = 255
	ps.BatchUpdateInventory(updates)

	products, _ = ps.ListProducts("")
	for _, p := range products {
		fmt.Println(p.ID, p.Name, p.Quantity)
	}
}

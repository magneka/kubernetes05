package repo

import (
	"database/sql"

	"products-api/model"
)

func createProductsTable() error {
	query := `CREATE TABLE IF NOT EXISTS products (
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		description TEXT,
		price DECIMAL(10,2) NOT NULL,
		quantity INT NOT NULL DEFAULT 0
	)`
	_, err := db.Exec(query)
	return err
}

func CountProducts() (int, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM products").Scan(&count)
	return count, err
}

func ListProducts() ([]model.Product, error) {
	rows, err := db.Query("SELECT id, name, description, price, quantity FROM products ORDER BY id DESC LIMIT 200")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := []model.Product{}
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Quantity); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return products, nil
}

func CreateProduct(p *model.Product) error {
	result, err := db.Exec(
		"INSERT INTO products (name, description, price, quantity) VALUES (?, ?, ?, ?)",
		p.Name, p.Description, p.Price, p.Quantity,
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	p.ID = uint(id)
	return nil
}

func GetProduct(id int) (*model.Product, error) {
	var p model.Product
	err := db.QueryRow("SELECT id, name, description, price, quantity FROM products WHERE id = ?", id).
		Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Quantity)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func UpdateProduct(id int, p *model.Product) (bool, error) {
	result, err := db.Exec(
		"UPDATE products SET name = ?, description = ?, price = ?, quantity = ? WHERE id = ?",
		p.Name, p.Description, p.Price, p.Quantity, id,
	)
	if err != nil {
		return false, err
	}
	rowsAffected, _ := result.RowsAffected()
	return rowsAffected > 0, nil
}

func DeleteProduct(id int) (bool, error) {
	result, err := db.Exec("DELETE FROM products WHERE id = ?", id)
	if err != nil {
		return false, err
	}
	rowsAffected, _ := result.RowsAffected()
	return rowsAffected > 0, nil
}

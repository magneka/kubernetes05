package repo

import (
	"database/sql"

	"products-api/model"
)

func createCustomersTable() error {
	query := `CREATE TABLE IF NOT EXISTS customers (
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		email VARCHAR(255) NOT NULL,
		phone VARCHAR(50),
		address TEXT
	)`
	_, err := db.Exec(query)
	return err
}

func CountCustomers() (int, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM customers").Scan(&count)
	return count, err
}

func ListCustomers() ([]model.Customer, error) {
	rows, err := db.Query("SELECT id, name, email, phone, address FROM customers ORDER BY id DESC LIMIT 200")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	customers := []model.Customer{}
	for rows.Next() {
		var c model.Customer
		if err := rows.Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.Address); err != nil {
			return nil, err
		}
		customers = append(customers, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return customers, nil
}

func CreateCustomer(c *model.Customer) error {
	result, err := db.Exec(
		"INSERT INTO customers (name, email, phone, address) VALUES (?, ?, ?, ?)",
		c.Name, c.Email, c.Phone, c.Address,
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	c.ID = uint(id)
	return nil
}

func GetCustomer(id int) (*model.Customer, error) {
	var c model.Customer
	err := db.QueryRow("SELECT id, name, email, phone, address FROM customers WHERE id = ?", id).
		Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.Address)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func UpdateCustomer(id int, c *model.Customer) (bool, error) {
	result, err := db.Exec(
		"UPDATE customers SET name = ?, email = ?, phone = ?, address = ? WHERE id = ?",
		c.Name, c.Email, c.Phone, c.Address, id,
	)
	if err != nil {
		return false, err
	}
	rowsAffected, _ := result.RowsAffected()
	return rowsAffected > 0, nil
}

func DeleteCustomer(id int) (bool, error) {
	result, err := db.Exec("DELETE FROM customers WHERE id = ?", id)
	if err != nil {
		return false, err
	}
	rowsAffected, _ := result.RowsAffected()
	return rowsAffected > 0, nil
}

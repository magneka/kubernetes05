package repo

import (
	"database/sql"

	"products-api/model"
)

func createUsersTable() error {
	query := `CREATE TABLE IF NOT EXISTS users (
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		email VARCHAR(255) NOT NULL,
		password_hash VARCHAR(255) NOT NULL,
		enabled BOOLEAN NOT NULL DEFAULT true,
		retries INT NOT NULL DEFAULT 0
	)`
	_, err := db.Exec(query)
	return err
}

func CountUsers() (int, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	return count, err
}

func ListUsers() ([]model.User, error) {
	rows, err := db.Query("SELECT id, name, email, password_hash, enabled, retries FROM users ORDER BY id DESC LIMIT 200")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []model.User{}
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Enabled, &u.Retries); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return users, nil
}

func CreateUser(u *model.User) error {
	result, err := db.Exec(
		"INSERT INTO users (name, email, password_hash, enabled, retries) VALUES (?, ?, ?, ?, ?)",
		u.Name, u.Email, u.PasswordHash, u.Enabled, u.Retries,
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	u.ID = uint(id)
	return nil
}

func GetUser(id int) (*model.User, error) {
	var u model.User
	err := db.QueryRow("SELECT id, name, email, password_hash, enabled, retries FROM users WHERE id = ?", id).
		Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Enabled, &u.Retries)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func UpdateUser(id int, u *model.User) (bool, error) {
	result, err := db.Exec(
		"UPDATE users SET name = ?, email = ?, password_hash = ?, enabled = ?, retries = ? WHERE id = ?",
		u.Name, u.Email, u.PasswordHash, u.Enabled, u.Retries, id,
	)
	if err != nil {
		return false, err
	}
	rowsAffected, _ := result.RowsAffected()
	return rowsAffected > 0, nil
}

func DeleteUser(id int) (bool, error) {
	result, err := db.Exec("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		return false, err
	}
	rowsAffected, _ := result.RowsAffected()
	return rowsAffected > 0, nil
}

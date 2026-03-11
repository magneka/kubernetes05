package repo

import "database/sql"

var db *sql.DB

func Init(database *sql.DB) {
	db = database
}

func Ping() error {
	return db.Ping()
}

func CreateTables() error {
	if err := createProductsTable(); err != nil {
		return err
	}
	if err := createCustomersTable(); err != nil {
		return err
	}
	return createUsersTable()
}

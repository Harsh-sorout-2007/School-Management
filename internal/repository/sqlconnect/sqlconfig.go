package sqlconnect

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func ConnectDb() (*sql.DB, error) {
	dbname := os.Getenv("DB_NAME")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	port := os.Getenv("DB_PORT")
	// connectionString := "host=localhost port=5432 user=postgres password=harsh@160207 dbname=" + dbname + "sslmode=disable"
	connectionString := fmt.Sprintf(
		"host=localhost port=%s user=%s password=%s dbname=%s sslmode=disable",
		port, user, password, dbname,
	)
	db, err := sql.Open("pgx", connectionString)
	if err != nil {
		return nil, err
	}
	fmt.Println("Connected to sql")
	return db, nil
}

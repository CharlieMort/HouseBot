package bot

import (
	"database/sql"
	"fmt"
)

type UserStruct struct {
	userId int16
	name   string
}

type TransactionStruct struct {
	transactionId int16
	ownerId       int16
	title         string
	description   string
	amount        float32
}

func OpenDB() *sql.DB {
	db, err := sql.Open("sqlite", "C:/Users/charl/Documents/HouseBot/Bot/housedb.db")
	checkNilErr(err)
	return db
}

func DatabaseInit() {
	db := OpenDB()
	defer db.Close()

	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			userId INTEGER PRIMARY KEY, 
			name varchar(64)
		);`)
	checkNilErr(err)

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS transactions (
			transactionId INTEGER PRIMARY KEY, 
			ownerId int, 
			title varchar(64), 
			description varchar(128),
			amount real
		);`)
	checkNilErr(err)

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS recipients (
			transactionId INTEGER, 
			userId INTEGER,
			PRIMARY KEY (transactionId, userId)
		);`)
	checkNilErr(err)

	fmt.Println("Connected to HouseDB Successfully")

}

func CreateUser(name string, currDb *sql.DB) {
	var db *sql.DB
	if currDb == nil {
		db = OpenDB()
		defer db.Close()
	} else {
		db = currDb
	}

	_, err := db.Exec(fmt.Sprintf(`
		INSERT INTO users(userId, name) VALUES (NULL, '%s'); 
	`, name))

	checkNilErr(err)
}

func GetUser(name string) UserStruct {
	db := OpenDB()
	defer db.Close()

	row := db.QueryRow(fmt.Sprintf(`
		SELECT * FROM users WHERE name='%s';
	`, name))

	var user UserStruct
	err := row.Scan(&user.userId, &user.name)

	if err != nil {
		fmt.Printf("User Doesnt Exist...\nCreating User...\n")
		CreateUser(name, db)
		row := db.QueryRow(fmt.Sprintf(`
			SELECT * FROM users WHERE name='%s';
		`, name))
		row.Scan(&user.userId, &user.name)
	}
	return user
}

func GetAllUsers() string {
	db := OpenDB()
	defer db.Close()

	var out string
	rows, err := db.Query("SELECT * FROM users;")
	checkNilErr(err)
	// var rowsSl []UserRow
	for rows.Next() {
		var row UserStruct
		if err := rows.Scan(&row.userId, &row.name); err != nil {
			break
		}
		// rowsSl = append(rowsSl, row)
		out += fmt.Sprintf("%d %s\n", row.userId, row.name)
	}
	return out
}

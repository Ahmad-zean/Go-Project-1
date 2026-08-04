package main

import (
	"context"
	"database/sql"
	"fmt"
	"goproject/database"
)

func insert() {
	db, err := database.ConnectDB()
	if err != nil {
		fmt.Println("Error connecting to database:", err)
		return
	}
	defer db.Close()
	ctx := context.Background()
	script := "INSERT INTO pasien (first_name, last_name) VALUES (?, ?)"
	for {
		var choice string
		fmt.Print("Do you want to execute the script? (y/n): ")
		fmt.Scanln(&choice)
		if choice == "n" {
			break
		} else if choice != "y" {
			fmt.Println("Invalid choice. Please enter 'y' for yes or 'n' for no.")
			continue
		}
		var firstName, lastName string
		fmt.Print("Enter first name: ")
		fmt.Scanln(&firstName)
		fmt.Print("Enter last name: ")
		fmt.Scanln(&lastName)
		_, err = db.ExecContext(ctx, script, firstName, lastName)
		if err != nil {
			fmt.Println("Error executing script:", err)
			return
		}
		fmt.Println("Script executed successfully!")
	}
}

func show(db *sql.DB) {
	script := "SELECT * FROM pasien"
	rows, err := db.Query(script)
	if err != nil {
		fmt.Println("Error executing script:", err)
		return
	}
	for rows.Next() {
		var firstName, lastName string
		var id int
		err := rows.Scan(&id, &firstName, &lastName)
		if err != nil {
			fmt.Println("Error scanning row:", err)
			return
		}
		fmt.Printf("ID: %d, First Name: %s, Last Name: %s\n", id, firstName, lastName)
	}
	defer rows.Close()
}

func main() {
	db, err := database.ConnectDB()
	if err != nil {
		fmt.Println("Error connecting to database:", err)
		return
	}
	defer db.Close()
	insert()
	show(db)
}

package db

import (
	"database/sql"
	_ "github.com/go-sql-driver/mysql"
	"log"
)

var Conn *sql.DB

func InitDB() {
	var err error
	Conn, err = sql.Open("mysql", "root:root@tcp(127.0.0.1:3306)/totp_demo")
	if err != nil {
		log.Fatal(err)
	}

	if err := Conn.Ping(); err != nil {
		log.Fatal(err)
	}

	log.Println("Connected to MySQL")
}

package db

import (
	"database/sql"
	"log"
	"os"
	"time"

	_ "modernc.org/sqlite"
)

const schema string = `CREATE TABLE scheduler (
							id INTEGER PRIMARY KEY AUTOINCREMENT,
							date CHAR(8) NOT NULL DEFAULT "", 
							title VARCHAR(128) NOT NULL DEFAULT "",
							comment TEXT NOT NULL DEFAULT "",
							repeat VARCHAR(128) NOT NULL DEFAULT "");
                       
                       CREATE INDEX date_field ON scheduler (date);`

func Init(dbFile string) error {

	_, err := os.Stat(dbFile)

	var install bool
	if err != nil {
		install = true
		//	return err
	}

	// если install равен true, после открытия БД требуется выполнить
	if install {
		var db *sql.DB
		db, err = sql.Open("sqlite", dbFile)
		if err != nil {
			log.Println(err)
			return err
		}
		defer db.Close()

		db.SetMaxIdleConns(2)
		db.SetMaxOpenConns(5)
		db.SetConnMaxIdleTime(time.Minute * 5)
		db.SetConnMaxLifetime(time.Hour)

		// sql-запрос с CREATE TABLE и CREATE INDEX
		_, err = db.Exec(schema)
		if err != nil {
			log.Println(err)
			return err
		}
	}
	return err
}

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

func Init(dbFile string) (*sql.DB, error) {

	_, err := os.Stat(dbFile)

	install := err != nil
	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	db.SetMaxIdleConns(2)
	db.SetMaxOpenConns(5)
	db.SetConnMaxIdleTime(time.Minute * 5)
	db.SetConnMaxLifetime(time.Hour)

	if install {
		_, err = db.Exec(schema)
		if err != nil {
			log.Println(err)
			db.Close()
			return nil, err
		}
	}
	return db, err
}

package db

import (
	"database/sql"
	"fmt"
	"os"
)

const defaultDbFile = "scheduler.db"

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func BaseFile() string {
	v := os.Getenv("TODO_DBFILE")
	if v == "" {
		return defaultDbFile
	}
	return v
}

func AddTask(task *Task) (int64, error) {
	var id int64
	db, err := sql.Open("sqlite", BaseFile())
	if err != nil {
		fmt.Println(err)
		return 0, err
	}
	defer db.Close()
	// определите запрос
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (:date, :title, :comment, :repeat)`
	res, err := db.Exec(query,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat))
	if err == nil {
		id, err = res.LastInsertId()
	}
	return id, err
}

func Tasks(limit int) ([]*Task, error) {
	db, err := sql.Open("sqlite", BaseFile())
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	defer db.Close()

	query := `SELECT * FROM scheduler ORDER BY date LIMIT :limit`
	rows, err := db.Query(query, sql.Named("limit", limit))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []*Task

	for rows.Next() {
		var task Task

		if err = rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, err
		}

		res = append(res, &task)

	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return res, nil
}

func GetTask(id string) (*Task, error) {
	var task Task
	db, err := sql.Open("sqlite", BaseFile())
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	defer db.Close()

	query := `SELECT * FROM scheduler WHERE ID = :id`
	row := db.QueryRow(query, sql.Named("id", id))

	if err = row.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
		return nil, err
	}
	return &task, nil
}

func UpdateTask(task *Task) error {
	db, err := sql.Open("sqlite", BaseFile())
	if err != nil {
		fmt.Println(err)
		return err
	}
	defer db.Close()
	// параметры пропущены, не забудьте указать WHERE
	query := `UPDATE scheduler SET date = :date, title = :title, comment = :comment, repeat = :repeat WHERE ID = :id`
	res, err := db.Exec(query,
		sql.Named("id", task.ID),
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat))
	if err != nil {
		return err
	}
	// метод RowsAffected() возвращает количество записей к которым
	// была применена SQL команда
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf(`задача не найдена`)
	}
	return nil
}

func DeleteTask(id string) error {
	db, err := sql.Open("sqlite", BaseFile())
	if err != nil {
		fmt.Println(err)
		return err
	}
	defer db.Close()

	query := `DELETE FROM scheduler WHERE ID = :id`
	res, err := db.Exec(query, sql.Named("id", id))
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf(`задача не найдена`)
	}
	return nil
}

func UpdateDate(next string, id string) error {
	db, err := sql.Open("sqlite", BaseFile())
	if err != nil {
		fmt.Println(err)
		return err
	}
	defer db.Close()
	// параметры пропущены, не забудьте указать WHERE
	query := `UPDATE scheduler SET date = :date WHERE ID = :id`
	res, err := db.Exec(query,
		sql.Named("id", id),
		sql.Named("date", next),
	)
	if err != nil {
		return err
	}
	// метод RowsAffected() возвращает количество записей к которым
	// была применена SQL команда
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf(`задача не найдена`)
	}
	return nil
}

func SearchTask(search string, limit int) ([]*Task, error) {
	db, err := sql.Open("sqlite", BaseFile())
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	defer db.Close()

	//query := `SELECT * FROM scheduler WHERE lower(title) LIKE ':search' OR lower(comment) LIKE ':search' ORDER BY date LIMIT :limit`
	query := `SELECT * FROM scheduler WHERE lower(title) LIKE lower(:search) OR lower(comment) LIKE lower(:search) ORDER BY date LIMIT :limit`
	//fmt.Printf("%+v", query)
	rows, err := db.Query(query,
		sql.Named("limit", limit),
		sql.Named("search", "%"+search+"%"))

	//fmt.Printf("%+v", sql.Named("search", "%"+search+"%"))

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []*Task

	for rows.Next() {
		var task Task

		if err = rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, err
		}

		res = append(res, &task)

	}
	//fmt.Printf("%+v", res)
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return res, nil

}

func SearchDateTask(search string, limit int) ([]*Task, error) {
	db, err := sql.Open("sqlite", BaseFile())
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	defer db.Close()

	//query := `SELECT * FROM scheduler WHERE lower(title) LIKE ':search' OR lower(comment) LIKE ':search' ORDER BY date LIMIT :limit`
	query := `SELECT * FROM scheduler WHERE date = :date LIMIT :limit `
	//fmt.Printf("%+v", query)
	rows, err := db.Query(query,
		sql.Named("limit", limit),
		sql.Named("date", search))

	//fmt.Printf("%+v", sql.Named("search", "%"+search+"%"))

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []*Task

	for rows.Next() {
		var task Task

		if err = rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, err
		}

		res = append(res, &task)

	}
	//fmt.Printf("%+v", res)
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return res, nil

}

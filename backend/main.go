package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var requestCount uint64 = 0
var db *sql.DB

func main() {
	var err error

	// Считываем строку подключения из переменной окружения POSTGRES_CONN_STR
	connStr := os.Getenv("POSTGRES_CONN_STR")
	if connStr == "" {
		log.Fatal("Переменная окружения POSTGRES_CONN_STR не установлена")
	}

	db, err = sql.Open("pgx", connStr)
	if err != nil {
		log.Fatalf("Ошибка подключения к БД: %v", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatalf("Не удалось пинговать БД: %v", err)
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS visits (
			id SERIAL PRIMARY KEY,
			visited_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		log.Fatalf("Ошибка создания таблицы: %v", err)
	}

	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		count := atomic.LoadUint64(&requestCount)
		fmt.Fprintf(w, "requests_total %d\n", count)
	})

	http.HandleFunc("/main", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddUint64(&requestCount, 1)
		_, err := db.Exec("INSERT INTO visits (visited_at) VALUES (CURRENT_TIMESTAMP)")
		if err != nil {
			log.Printf("Ошибка вставки в БД: %v", err)
		}
		fmt.Fprintln(w, "Приветствие от Go backend с записью в БД!")
	})

	http.HandleFunc("/visits", func(w http.ResponseWriter, r *http.Request) {
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM visits").Scan(&count)
		if err != nil {
			http.Error(w, "Ошибка запроса к БД", 500)
			return
		}
		fmt.Fprintf(w, "Количество посещений /main: %d\n", count)
	})

	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}


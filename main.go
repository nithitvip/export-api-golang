package main

import (
	"database/sql"
	"log"
	"net/http"
	_ "net/http/pprof"

	_ "github.com/lib/pq"

	"yourapp/internal/handler"
	"yourapp/internal/repository"
	"yourapp/internal/service"
)

func main() {
	db, err := sql.Open("postgres", "postgres://appuser:apppass@localhost:5432/appdb?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	repo := repository.NewOrderRepository(db)
	svc := service.NewExportService(repo)
	h := handler.NewExportHandler(svc)

	http.HandleFunc("/export", h.ExportOrders)

	log.Println("API listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

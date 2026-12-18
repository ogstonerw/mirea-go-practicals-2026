package main

import (
	"example.com/pz6-gorm/internal/db"
	httpapi "example.com/pz6-gorm/internal/http"
	"example.com/pz6-gorm/internal/models"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	d := db.Connect()
	// Автоматически создаст (или обновит) таблицы под наши модели
	if err := d.AutoMigrate(&models.User{}, &models.Note{}, &models.Tag{}); err != nil {
		log.Fatal("migrate:", err)
	}
	r := httpapi.BuildRouter(d)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := "127.0.0.1:" + port
	log.Println("listening on", addr)
	server := &http.Server{Addr: addr, Handler: r, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}

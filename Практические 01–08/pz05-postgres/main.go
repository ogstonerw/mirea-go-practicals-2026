package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/joho/godotenv"
	"log"
	"os"
	"time"
)

func main() {
	poolCheck := flag.Bool("pool-check", false, "compare pool sizes with read-only SQL queries")
	flag.Parse()
	// .env не обязателен; если файла нет — ошибка игнорируется
	_ = godotenv.Load()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("Set DATABASE_URL to the PostgreSQL connection URL")
	}
	db, err := openDB(dsn)
	if err != nil {
		log.Fatalf("openDB error: %v", err)
	}
	defer db.Close()
	if *poolCheck {
		if err := comparePool(db); err != nil {
			log.Fatalf("pool check: %v", err)
		}
		return
	}
	repo := NewRepo(db)
	// 1) Вставим пару задач
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	titles := []string{"Сделать ПЗ №5", "Купить кофе", "Проверить отчёты"}
	var firstID int
	for _, title := range titles {
		id, err := repo.CreateTask(ctx, title)
		if err != nil {
			log.Fatalf("CreateTask error: %v", err)
		}
		log.Printf("Inserted task id=%d (%s)", id, title)
		if firstID == 0 {
			firstID = id
		}
	}
	if err := repo.CreateMany(ctx, []string{"Прочитать про транзакции", "Проверить пул"}); err != nil {
		log.Fatalf("CreateMany: %v", err)
	}
	// 2) Прочитаем список задач
	ctxList, cancelList := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelList()
	tasks, err := repo.ListTasks(ctxList)
	if err != nil {
		log.Fatalf("ListTasks error: %v", err)
	}
	// 3) Напечатаем
	fmt.Println("=== Tasks ===")
	for _, t := range tasks {
		fmt.Printf("#%d | %-24s | done=%-5v | %s\n",
			t.ID, t.Title, t.Done, t.CreatedAt.Format(time.RFC3339))
	}
	task, err := repo.FindByID(ctxList, firstID)
	if err != nil {
		log.Fatalf("FindByID: %v", err)
	}
	fmt.Printf("FindByID: #%d %s\n", task.ID, task.Title)
	pending, err := repo.ListDone(ctxList, false)
	if err != nil {
		log.Fatalf("ListDone: %v", err)
	}
	fmt.Printf("Incomplete tasks: %d\n", len(pending))
	pool := db.Stats()
	fmt.Printf("Pool: max=%d open=%d idle=%d waits=%d wait_time=%s\n", pool.MaxOpenConnections, pool.OpenConnections, pool.Idle, pool.WaitCount, pool.WaitDuration)
}

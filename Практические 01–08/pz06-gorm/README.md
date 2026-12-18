# Практическое занятие № 6 — GORM и связи

ФИО: ____________________ · Группа: ____________________ · Курс: ____

[Репозиторий на GitHub](https://github.com/maxdo1511/mirea-go-practicals)

[Вывод проверки в PNG](verification.png)

GORM сопоставляет структуры Go с таблицами PostgreSQL и формирует SQL для типовых операций. Здесь `AutoMigrate` создаёт таблицы пользователей, заметок, тегов и связующую таблицу. Заметка имеет одного автора, а теги могут принадлежать нескольким заметкам. `Preload("User").Preload("Tags")` загружает связанные записи при чтении. Транзакция сохраняет заметку и её теги как единую операцию.

~~~powershell
$env:DB_DSN = 'postgres://lab:lab_local@127.0.0.1:55432/lab?sslmode=disable'
go run ./cmd/server
~~~

PostgreSQL запускается из родительской папки командой `docker compose -p mirea-labs-2026 up -d --wait postgres`.

~~~powershell
$base = 'http://127.0.0.1:8080'
$email = "author-$([guid]::NewGuid())@example.test"
$user = Invoke-RestMethod "$base/users" -Method Post -ContentType 'application/json' -Body (@{name='Lab author'; email=$email} | ConvertTo-Json)
$note = Invoke-RestMethod "$base/notes" -Method Post -ContentType 'application/json' -Body (@{title='GORM'; content='Relations'; userId=$user.ID; tags=@('go','sql')} | ConvertTo-Json)
Invoke-RestMethod "$base/notes/$($note.ID)" | ConvertTo-Json -Depth 5
~~~

Электронная почта уникальна. Повторная регистрация даёт 409, а тег с тем же именем переиспользуется. Отдельная транзакция предотвращает создание заметки с частичным набором тегов. `AutoMigrate` удобен для стенда, а для сложного изменения производственной схемы нужны версионированные миграции. [Фактические ответы и схема из psql](verification.txt)

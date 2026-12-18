# Практическое занятие № 8 — CRUD в MongoDB

ФИО: ____________________ · Группа: ____________________ · Курс: ____

Требования — Go 1.22 или новее, Docker Compose и curl либо PowerShell. `cmd/api` собирает сервис, `internal/db` подключает MongoDB, `internal/notes` содержит модель, репозиторий и маршруты.

~~~powershell
docker compose -p mirea-lab-mongo-2026 up -d --wait
Copy-Item .env.example .env
go run ./cmd/api
~~~

В другом терминале:

~~~powershell
$base = 'http://127.0.0.1:8080/api/v1/notes'
$title = "First-$([guid]::NewGuid())"
$note = Invoke-RestMethod $base -Method Post -ContentType 'application/json' -Body (@{title=$title; content='Hello Mongo'} | ConvertTo-Json)
curl.exe -i "${base}?q=First&limit=5&skip=0"
curl.exe -i "$base/$($note.id)"
Invoke-WebRequest "$base/$($note.id)" -Method Patch -ContentType 'application/json' -Body '{"content":"Updated"}'
curl.exe -i -X DELETE "$base/$($note.id)"
~~~

Ожидаемые статусы по порядку — 201, 200, 200, 200, 204. Поиск воспринимает текст буквально. Параметры `limit` и `skip` управляют страницей. `PATCH` обновляет только присланные поля через `$set`. MongoDB хранит ключ как BSON ObjectID, а JSON возвращает его в 24-символьном шестнадцатеричном виде. Уникальный индекс по заголовку исключает дубли и даёт HTTP 409, составной индекс поддерживает сортировку списка. Вызовы к базе имеют таймауты. [Фактические ответы всех операций](verification.txt)

При отказе соединения проверьте, запущен ли контейнер и свободен ли порт 27017. При ошибке входа сверьте параметры MongoDB в `.env`, включая `authSource=admin`. Для нового запуска с другим заголовком можно использовать пример с GUID выше.

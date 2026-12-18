# Практическая работа № 11. REST API заметок

ФИО: ____________________ · Группа: ____________________ · Курс: ____

## Цель и структура

Реализовать CRUD в слоистой архитектуре. [Точка входа](cmd/api/main.go) запускает сервер. [HTTP-слой](internal/http/notes.go) сопоставляет методы и маршруты, валидирует формат и формирует JSON. [Сервис](internal/core/note.go) проверяет заголовок, [репозиторий](internal/repo/memory.go) управляет конкурентным доступом к данным. Вычисление HTTP-статусов находится в обработчиках, поэтому репозиторий можно заменить PostgreSQL без изменения маршрутов.

~~~text
cmd/api → notes.go → internal/http → internal/core → Repository
                                      internal/repo/memory.go
~~~

~~~powershell
go run ./cmd/api
~~~

| Метод | Путь | Результат |
|---|---|---|
| GET | /api/v1/notes | 200 и массив |
| POST | /api/v1/notes | 201 и Location |
| GET | /api/v1/notes/{id} | 200 или 404 |
| PUT | /api/v1/notes/{id} | 200, 400 или 404 |
| DELETE | /api/v1/notes/{id} | 204 или 404 |

Пример создания: `Invoke-RestMethod http://127.0.0.1:8080/api/v1/notes -Method Post -ContentType 'application/json' -Body '{"title":"Go notes","content":"Learn REST"}'`.

[Ответы всех операций и негативных сценариев](verification.txt)

![Фактические ответы REST API](verification.png)

## Вывод

REST описывает ресурсы через URI и стандартные методы HTTP. Каждый запрос содержит данные, необходимые для его обработки. Префикс v1 даёт возможность развивать новую версию API, сохраняя контракт для текущих клиентов.

# Практическое занятие № 1 — окружение Go и HTTP

ФИО: ____________________ · Группа: ____________________ · Курс: ____

[Репозиторий на GitHub](https://github.com/maxdo1511/mirea-go-practicals)

[Вывод проверки в PNG](verification.png)

Цель — собрать первый Go-сервис и подключить внешнюю библиотеку. Точка входа в `cmd/server/main.go`. Маршрут `/hello` отвечает текстом, `/user` формирует JSON и новый UUID v4, `/health` возвращает состояние и время UTC в RFC3339. Запросы записываются в лог, порт можно изменить через `APP_PORT`.

~~~powershell
go version
git --version
go mod tidy
go run ./cmd/server
~~~

В другом окне:

~~~powershell
curl.exe -i http://127.0.0.1:8080/hello
curl.exe -i http://127.0.0.1:8080/user
curl.exe -i http://127.0.0.1:8080/health
~~~

После остановки сервера:

~~~powershell
go fmt ./...
go vet ./...
go build -o helloapi.exe ./cmd/server
.\helloapi.exe
~~~

Статус обоих основных запросов — 200. Ожидаемое тело `/hello` — `Hello, world!`. Для `/user` ожидается `application/json` и поля `id`, `name`. Повторный запрос должен дать другой UUID. Фактические ответы и версии инструментов приведены в [логе проверки](verification.txt).

[Готовый бинарник для Windows x64](helloapi.exe)

`go.mod` определяет модуль и версии зависимостей. `go.sum` позволяет проверять контрольные суммы модулей. `go run` компилирует и запускает программу, `go build` оставляет исполняемый файл для повторного запуска. Заголовок Content-Type сообщает клиенту, каким способом разобрать ответ.

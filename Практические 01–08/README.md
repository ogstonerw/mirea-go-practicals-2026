# Практические занятия по технологиям индустриального программирования

ФИО: ____________________ · Группа: ____________________ · Курс: ____

Восемь самостоятельных модулей Go. В каждой папке есть исходники, инструкция запуска и отчёт. Файл `verification.txt` содержит результат фактической проверки.

| № | Проект | Тема |
|---|---|---|
| 1 | [helloapi](pz01-helloapi/) | HTTP и UUID |
| 2 | [myapp](pz02-myapp/) | Структура Go-проекта |
| 3 | [HTTP](pz03-http/) | Маршрутизация и запросы на net/http |
| 4 | [ToDo](pz04-todo/) | CRUD, chi и CORS |
| 5 | [PostgreSQL](pz05-postgres/) | database/sql и транзакции |
| 6 | [GORM](pz06-gorm/) | Миграции и связи между таблицами |
| 7 | [Redis](pz07-redis/) | Кэш с TTL |
| 8 | [MongoDB](pz08-mongo/) | CRUD заметок и индексы |

## Запуск инфраструктуры

Для ПЗ № 1–4 достаточно Go 1.22 или новее. Для остальных потребуются Docker Desktop с Compose и PowerShell 7 для общего скрипта проверки. Из этой папки запустите:

~~~powershell
docker compose -p mirea-labs-2026 up -d --wait
docker compose -p mirea-lab-mongo-2026 -f .\pz08-mongo\docker-compose.yml up -d --wait
pwsh -File .\Проверка.ps1
~~~

В скрипте можно выбрать номера работ через `-Practice`. Тестовые HTTP-серверы слушают loopback на портах 18081–18088 и завершаются по окончании проверки. При запуске вручную каждый сервис по умолчанию использует порт 8080. PostgreSQL, Redis и MongoDB доступны с этой машины на портах 55432, 6379 и 27017 соответственно.

После работы контейнеры можно остановить командами `docker compose -p mirea-labs-2026 stop` и `docker compose -p mirea-lab-mongo-2026 -f .\pz08-mongo\docker-compose.yml stop`.

## Остальные методички

Работы № 9–16 посвящены регистрации с bcrypt, JWT и ролям, слоистому REST API, Swagger/OpenAPI, профилированию pprof, оптимизации SQL и пула, модульным тестам и интеграционным тестам с Docker.

# Практическая работа № 9. Регистрация и вход с bcrypt

ФИО: ____________________ · Группа: ____________________ · Курс: ____

## Цель и решение

[HTTP-сервис](cmd/api/main.go) валидирует и нормализует email, хэширует пароль при регистрации и сравнивает его с хэшем при входе. [Репозиторий](internal/users/postgres.go) создаёт таблицу с уникальным email, использует параметры SQL и возвращает конфликт по коду PostgreSQL 23505. JSON содержит только id и email. Для неверного пароля и неизвестного пользователя ответ одинаковый.

## Запуск

В PowerShell из каталога работы:

~~~powershell
docker compose -p mirea-pz16 -f ../pz16-integration/docker-compose.yml up -d --wait
$env:DB_DSN = 'postgres://labtest:local_test_only@127.0.0.1:54321/notes_test?sslmode=disable'
$env:BCRYPT_COST = '10'
$env:APP_ADDR = '127.0.0.1:8080'
go run ./cmd/api
~~~

В другом терминале отправьте JSON с учебным email и паролем:

~~~powershell
$base = 'http://127.0.0.1:8080/auth'
$email = "demo-$([guid]::NewGuid())@example.test"
$data = @{email=$email; password='LocalDemo123!'} | ConvertTo-Json
Invoke-WebRequest "$base/register" -Method Post -ContentType 'application/json' -Body $data
Invoke-WebRequest "$base/register" -Method Post -ContentType 'application/json' -Body $data -SkipHttpErrorCheck
Invoke-WebRequest "$base/login" -Method Post -ContentType 'application/json' -Body $data
Invoke-WebRequest "$base/login" -Method Post -ContentType 'application/json' -Body (@{email=$email;password='incorrect'} | ConvertTo-Json) -SkipHttpErrorCheck
~~~

Ожидаемые статусы по порядку — 201, 409, 200 и 401. [Результаты проверки и состояние схемы](verification.txt)

![Фактические ответы регистрации и входа](verification.png)

## Вывод

Случайная соль bcrypt даёт разные хэши одинакового пароля. Параметр cost задаёт вычислительную цену проверки и затрудняет массовый перебор хэшей после утечки. Его выбирают по замерам на целевом оборудовании. Одинаковая ошибка входа скрывает, существует ли email. Здесь вход подтверждает пару email и пароль. Выпуск токенов реализован в ПЗ № 10.

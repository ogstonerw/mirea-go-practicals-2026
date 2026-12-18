# Практическое занятие № 7 — Redis и TTL

ФИО: ____________________ · Группа: ____________________ · Курс: ____

[Репозиторий на GitHub](https://github.com/maxdo1511/mirea-go-practicals)

[Вывод проверки в PNG](verification.png)

Из родительского каталога запустите `docker compose -p mirea-labs-2026 up -d --wait redis`. Из этой папки:

~~~powershell
go run ./cmd/server
~~~

В другом терминале:

~~~powershell
$base = 'http://127.0.0.1:8080'
curl.exe -i "$base/set?key=demo&value=hello"
curl.exe -i "$base/get?key=demo"
curl.exe -i "$base/ttl?key=demo"
Start-Sleep -Seconds 11
curl.exe -i "$base/get?key=demo"
curl.exe -i "$base/ttl?key=demo"
~~~

`SET` сохраняет значение на 10 секунд. `GET` извлекает строку, `TTL` возвращает оставшееся время, а после удаления ключа возвращает код Redis −2. После истечения срока API отдаёт 404 на чтение. Если сервер Redis недоступен, API отвечает 503.

Redis хранит данные в памяти и поддерживает строки, хэши, списки, множества и другие структуры. Кэш позволяет читать часто запрашиваемые результаты без повторного запроса в PostgreSQL. TTL ограничивает срок использования и освобождает память. [Фактические запросы до и после истечения TTL](verification.txt)

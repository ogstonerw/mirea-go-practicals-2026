# Практическое занятие № 4 — ToDo API на chi

**ФИО:** Стоянов Никита Сергеевич<br>
**Группа:** ЭФМО-02-26<br>
**Дата работы:** 24.11.2026

Цель — реализовать CRUD с маршрутизацией chi. `main.go` собирает приложение. `internal/task` содержит модель, хранилище и обработчики. `pkg/middleware` содержит журнал запросов и CORS.

~~~powershell
go run .
~~~

В другом терминале:

~~~powershell
$base = 'http://127.0.0.1:8080'
$task = Invoke-RestMethod "$base/api/tasks" -Method Post -ContentType 'application/json' -Body '{"title":"Learn chi"}'
curl.exe -i "$base/api/tasks"
curl.exe -i "$base/api/tasks/$($task.id)"
Invoke-WebRequest "$base/api/tasks/$($task.id)" -Method Put -ContentType 'application/json' -Body '{"title":"Practice chi","done":true}'
curl.exe -i -X DELETE "$base/api/tasks/$($task.id)"
~~~

| Запрос | Ожидаемый статус | Проверяемое поведение |
|---|---:|---|
| POST /api/tasks | 201 | Задача создана |
| GET /api/tasks | 200 | Список содержит задачу |
| GET /api/tasks/{id} | 200 | Возвращены поля задачи |
| PUT /api/tasks/{id} | 200 | Заголовок и флаг обновлены |
| DELETE /api/tasks/{id} | 204 | Тело пустое |
| GET по удалённому ID | 404 | JSON-ошибка |
| GET по нечисловому ID | 400 | JSON-ошибка |
| OPTIONS /api/tasks | 204 | Заголовки CORS |

Хранилище возвращает копии задач, поэтому параллельное изменение задачи не меняет ответ, который уже готовится к отправке. Данные живут до перезапуска процесса. Фактические ответы в [логе](verification.txt).

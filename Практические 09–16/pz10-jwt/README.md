# Практическая работа № 10. JWT и права доступа

ФИО: ____________________ · Группа: ____________________ · Курс: ____

## Цель и решение

[HTTP-маршруты и middleware](cmd/server/main.go) сначала проверяют Bearer access-токен, затем применяют роль и проверку владельца. [Сервис токенов](internal/auth/tokens.go) подписывает HS256 и проверяет алгоритм, issuer, audience, срок и назначение токена. Access действует 15 минут, refresh — 7 дней. Успешный refresh выдаёт новую пару и атомарно отзывает старый refresh по jti до его истечения. Список отзыва хранится в памяти процесса.

## Запуск и проверка

~~~powershell
$env:JWT_SECRET = [Convert]::ToHexString([Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
$env:DEMO_PASSWORD = 'LocalDemo123!'
go run ./cmd/server
~~~

В другом PowerShell 7:

~~~powershell
$base = 'http://127.0.0.1:8080/api/v1'
function Login($email) {
    Invoke-RestMethod "$base/login" -Method Post -ContentType 'application/json' -Body (@{email=$email;password='LocalDemo123!'} | ConvertTo-Json)
}
$admin = Login 'admin@example.test'
$user = Login 'user@example.test'
curl.exe -i "$base/me" -H "Authorization: Bearer $($admin.access_token)"
curl.exe -i "$base/admin/stats" -H "Authorization: Bearer $($admin.access_token)"
curl.exe -i "$base/admin/stats" -H "Authorization: Bearer $($user.access_token)"
curl.exe -i "$base/users/1" -H "Authorization: Bearer $($user.access_token)"
$payload = @{refresh_token=$user.refresh_token} | ConvertTo-Json
$next = Invoke-RestMethod "$base/refresh" -Method Post -ContentType 'application/json' -Body $payload
curl.exe -i "$base/me" -H "Authorization: Bearer $($next.access_token)"
Invoke-WebRequest "$base/refresh" -Method Post -ContentType 'application/json' -Body $payload -SkipHttpErrorCheck
~~~

[Журнал проверки без выгрузки самих токенов](verification.txt)

![Фактические ответы проверки ролей и refresh](verification.png)

## Вывод

RBAC ограничивает статистику администратора по роли. ABAC использует атрибуты ресурса и токена, сравнивая ID владельца с sub. Код 401 сообщает об отсутствии действительных учётных данных, 403 — о недостаточных правах. Access-токен проверяется без серверной сессии, а одноразовый refresh требует состояния между запросами. В учебной реализации состояние отзыва очищается при перезапуске.

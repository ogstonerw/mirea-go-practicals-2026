# Проверочные запросы

Команды рассчитаны на новый процесс сервера. Первая задача получит ID 1. В PowerShell 7 тело передаётся параметром `-Body`, JSON заголовок задаётся через `-ContentType`.

~~~powershell
$base = 'http://127.0.0.1:8080'
curl.exe -i "$base/health"                                      # 200
Invoke-WebRequest "$base/tasks" -Method Post -ContentType 'application/json' -Body '{"title":"Buy milk"}' # 201
curl.exe -i "$base/tasks?q=MILK"                               # 200, список с Buy milk
curl.exe -i "$base/tasks/1"                                     # 200
curl.exe -i "$base/tasks/abc"                                   # 400
Invoke-WebRequest "$base/tasks/1" -Method Patch -ContentType 'application/json' -Body '{"done":true}' # 200
curl.exe -i -X DELETE "$base/tasks/1"                            # 204
curl.exe -i "$base/tasks/1"                                     # 404
~~~

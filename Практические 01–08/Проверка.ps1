param(
    [int[]]$Practice = (1..8),
    [string]$Go = 'go',
    [string]$BinaryDirectory,
    [string]$PostgresURL = 'postgres://lab:lab_local@127.0.0.1:55432/lab?sslmode=disable'
)

$ErrorActionPreference = 'Stop'
$OutputEncoding = [Console]::OutputEncoding = [Text.UTF8Encoding]::new()
$entries = @('./cmd/server', './cmd/myapp', './cmd/server', '.', '.', './cmd/server', './cmd/server', './cmd/api')
$projects = @(Get-ChildItem -LiteralPath $PSScriptRoot -Directory | Where-Object Name -Match '^pz\d\d-' | Sort-Object Name)
if (!$BinaryDirectory) {
    $BinaryDirectory = Join-Path $PSScriptRoot '.build'
}
$BinaryDirectory = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($BinaryDirectory)
New-Item -ItemType Directory -Path $BinaryDirectory -Force | Out-Null
$goVersion = & $Go version
if ($LASTEXITCODE -ne 0) { throw 'Go version check failed' }

function Invoke-CheckedRequest($method, $path, $expected, $body, $headers) {
    $uri = "$base$path"
    $cmd = @{ Uri=$uri; Method=$method; SkipHttpErrorCheck=$true; TimeoutSec=8 }
    if ($null -ne $body) {
        $cmd.ContentType = 'application/json'
        $cmd.Body = ConvertTo-Json -InputObject $body -Compress -Depth 8
    }
    if ($null -ne $headers) { $cmd.Headers = $headers }
    $response = Invoke-WebRequest @cmd
    ">>> $method $path -> $($response.StatusCode)" | Out-Host
    if ($cmd.Body) { "Request body: $($cmd.Body)" | Out-Host }
    foreach ($header in @('Content-Type', 'Access-Control-Allow-Origin', 'Access-Control-Allow-Methods')) {
        if ($response.Headers.ContainsKey($header)) {
            "$($header): $($response.Headers[$header] -join ', ')" | Out-Host
        }
    }
    if ($response.Content) { $response.Content.Trim() | Out-Host }
    if ([int]$response.StatusCode -ne $expected) {
        throw "Expected $expected for $method $path, got $($response.StatusCode)"
    }
    return $response
}

function Assert-Result($condition, $description) {
    if (!$condition) { throw $description }
    "PASS: $description" | Out-Host
}

function Invoke-Postgres([string[]]$argList) {
    & docker compose -p mirea-labs-2026 -f (Join-Path $PSScriptRoot 'docker-compose.yml') exec -T postgres psql -U lab -d lab @argList
    if ($LASTEXITCODE -ne 0) { throw 'psql failed' }
}

$failures = @()
foreach ($number in $Practice) {
    if ($number -lt 1 -or $number -gt 8) { throw "Invalid practice number $number" }
    $project = $projects[$number - 1]
    $binary = Join-Path $BinaryDirectory "$($project.Name).exe"
    $serverOut = Join-Path $BinaryDirectory "$($project.Name).stdout"
    $serverErr = Join-Path $BinaryDirectory "$($project.Name).stderr"
    $transcript = Join-Path $project.FullName 'verification.txt'
    $process = $null
    Push-Location -LiteralPath $project.FullName
    Start-Transcript -LiteralPath $transcript | Out-Null
    try {
        "$($project.Name) — verification" | Out-Host
        $goVersion | Out-Host
        & git --version | Out-Host
        & $Go test ./... | Out-Host
        if ($LASTEXITCODE -ne 0) { throw 'go test failed' }
        & $Go vet ./... | Out-Host
        if ($LASTEXITCODE -ne 0) { throw 'go vet failed' }
        & $Go build -o $binary $entries[$number - 1] | Out-Host
        if ($LASTEXITCODE -ne 0) { throw 'go build failed' }
        'PASS: go test, go vet, go build' | Out-Host
        if ($number -eq 5) {
            $env:DATABASE_URL = $PostgresURL
            Invoke-Postgres @('-c', 'SELECT version();', '-c', '\d tasks') | Out-Host
            & $binary 2>&1 | Out-Host
            if ($LASTEXITCODE -ne 0) { throw 'PostgreSQL demo failed' }
            & $binary -pool-check 2>&1 | Out-Host
            if ($LASTEXITCODE -ne 0) { throw 'PostgreSQL pool check failed' }
            Invoke-Postgres @('-c', 'SELECT * FROM tasks ORDER BY id;') | Out-Host
            'PASS: parameterized insert, select, filter, read by ID and transaction' | Out-Host
            continue
        }

        $env:PORT = $env:APP_PORT = [string](18080 + $number)
        $env:HTTP_ADDR = "127.0.0.1:$($env:PORT)"
        $env:DB_DSN = $PostgresURL
        $base = "http://$($env:HTTP_ADDR)"
        $process = Start-Process -FilePath $binary -WindowStyle Hidden -PassThru -RedirectStandardOutput $serverOut -RedirectStandardError $serverErr
        $readyPath = switch ($number) { 1 { '/hello' } 2 { '/ping' } default { '/health' } }
        $ready = $false
        for ($attempt=0; $attempt -lt 45; $attempt++) {
            if ($process.HasExited) { throw 'Server terminated before accepting requests' }
            & curl.exe -fs --max-time 1 "$base$readyPath" | Out-Null
            if ($LASTEXITCODE -eq 0) { $ready = $true; break }
            Start-Sleep -Milliseconds 300
        }
        if (!$ready) { throw "Server not ready at $base" }
        switch ($number) {
            1 {
                $response = Invoke-CheckedRequest GET /hello 200
                Assert-Result ($response.Content.Trim() -eq 'Hello, world!') 'hello response'
                $response = Invoke-CheckedRequest GET /user 200
                $user = $response.Content | ConvertFrom-Json
                $second = (Invoke-CheckedRequest GET /user 200).Content | ConvertFrom-Json
                Assert-Result ($user.name -eq 'Gopher' -and $user.id -match '^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$' -and $user.id -ne $second.id) 'UUID v4 is generated per request'
                $null = Invoke-CheckedRequest GET /health 200
            }
            2 {
                Get-ChildItem -LiteralPath $project.FullName -Recurse -File -Filter '*.go' | ForEach-Object { Resolve-Path -Relative $_.FullName } | Out-Host
                $null = Invoke-CheckedRequest GET / 200
                $response = Invoke-CheckedRequest GET /ping 200
                $ping = $response.Content | ConvertFrom-Json
                Assert-Result ($ping.status -eq 'ok' -and [bool]$ping.time) 'JSON ping includes status and time'
            }
            3 {
                $null = Invoke-CheckedRequest GET /health 200
                $task = (Invoke-CheckedRequest POST /tasks 201 @{ title='Buy milk' }).Content | ConvertFrom-Json
                $null = Invoke-CheckedRequest GET '/tasks?q=MILK' 200
                $null = Invoke-CheckedRequest GET "/tasks/$($task.id)" 200
                $null = Invoke-CheckedRequest POST /tasks 400 @{ title='' }
                $null = Invoke-CheckedRequest GET /tasks/abc 400
                $task = (Invoke-CheckedRequest PATCH "/tasks/$($task.id)" 200 @{ done=$true }).Content | ConvertFrom-Json
                Assert-Result $task.done 'PATCH persisted the done flag'
                $null = Invoke-CheckedRequest DELETE "/tasks/$($task.id)" 204
                $null = Invoke-CheckedRequest GET "/tasks/$($task.id)" 404
            }
            4 {
                $task = (Invoke-CheckedRequest POST /api/tasks 201 @{ title='Learn chi' }).Content | ConvertFrom-Json
                $null = Invoke-CheckedRequest GET /api/tasks 200
                $null = Invoke-CheckedRequest GET "/api/tasks/$($task.id)" 200
                $task = (Invoke-CheckedRequest PUT "/api/tasks/$($task.id)" 200 @{ title='Practice chi'; done=$true }).Content | ConvertFrom-Json
                Assert-Result ($task.title -eq 'Practice chi' -and $task.done) 'PUT persisted both fields'
                $null = Invoke-CheckedRequest GET /api/tasks/x 400
                $null = Invoke-CheckedRequest DELETE "/api/tasks/$($task.id)" 204
                $null = Invoke-CheckedRequest GET "/api/tasks/$($task.id)" 404
                $cors = Invoke-CheckedRequest OPTIONS /api/tasks 204 $null @{ Origin='http://localhost:3000'; 'Access-Control-Request-Method'='POST' }
                Assert-Result $cors.Headers.ContainsKey('Access-Control-Allow-Origin') 'CORS preflight'
            }
            6 {
                $email = "lab-$([guid]::NewGuid().ToString('N'))@example.test"
                $user = (Invoke-CheckedRequest POST /users 201 @{ name='Lab author'; email=$email }).Content | ConvertFrom-Json
                $null = Invoke-CheckedRequest POST /users 409 @{ name='Duplicate'; email=$email }
                $note = (Invoke-CheckedRequest POST /notes 201 @{ title='GORM notes'; content='Associations'; userId=$user.ID; tags=@('go','postgres','go') }).Content | ConvertFrom-Json
                $related = (Invoke-CheckedRequest GET "/notes/$($note.ID)" 200).Content | ConvertFrom-Json
                Assert-Result ($related.User.Email -eq $email -and $related.Tags.Count -eq 2) 'note loads the author and both GORM tags'
                Invoke-Postgres @('-c', '\d notes', '-c', '\d note_tags') | Out-Host
            }
            7 {
                $key = "demo-$([guid]::NewGuid().ToString('N').Substring(0,8))"
                $null = Invoke-CheckedRequest GET "/set?key=$key&value=hello" 200
                $reply = Invoke-CheckedRequest GET "/get?key=$key" 200
                Assert-Result ($reply.Content -match '=hello') 'cached value'
                $ttl = Invoke-CheckedRequest GET "/ttl?key=$key" 200
                Assert-Result ($ttl.Content -match ': (?:10|[1-9]) seconds') 'positive TTL'
                Start-Sleep -Seconds 11
                $null = Invoke-CheckedRequest GET "/get?key=$key" 404
                $ttl = Invoke-CheckedRequest GET "/ttl?key=$key" 200
                Assert-Result ($ttl.Content -match ': -2 seconds') 'Redis confirmed expired key'
            }
            8 {
                $title = "Lab-note-$([guid]::NewGuid().ToString('N').Substring(0,10))"
                $note = (Invoke-CheckedRequest POST /api/v1/notes 201 @{ title=$title; content='Mongo original' }).Content | ConvertFrom-Json
                Assert-Result ($note.id -match '^[0-9a-f]{24}$') 'MongoDB ObjectID'
                $path = "/api/v1/notes/$($note.id)"
                $items = Invoke-CheckedRequest GET "/api/v1/notes?limit=1&skip=0&q=$title" 200
                Assert-Result ($items.Content -match $note.id) 'MongoDB title filter and pagination'
                $null = Invoke-CheckedRequest GET $path 200
                $null = Invoke-CheckedRequest POST /api/v1/notes 409 @{ title=$title }
                $updated = (Invoke-CheckedRequest PATCH $path 200 @{ content='Mongo updated' }).Content | ConvertFrom-Json
                Assert-Result ($updated.title -eq $title -and $updated.content -eq 'Mongo updated') 'PATCH preserves the omitted title'
                $null = Invoke-CheckedRequest DELETE $path 204
                $null = Invoke-CheckedRequest GET $path 404
            }
        }
        'PASS: live HTTP checks' | Out-Host
    } catch {
        $failures += "$($project.Name): $_"
        "FAIL: $_" | Out-Host
    } finally {
        if ($process) {
            if (!$process.HasExited) { Stop-Process -Id $process.Id }
            Get-Content -LiteralPath $serverOut, $serverErr -Encoding UTF8 | Out-Host
        }
        Stop-Transcript | Out-Null
        $capture = @(Get-Content -LiteralPath $transcript)
        $first = [Array]::FindIndex($capture, [Predicate[object]]{ param($line) $line -like '*— verification' })
        $last = [Array]::FindLastIndex($capture, [Predicate[object]]{ param($line) $line -notmatch '^(\*+|.*transcript end.*|End time:.*|\s*)$' })
        if ($first -ge 0 -and $last -ge $first) {
            $folder = $project.FullName
            $clean = $capture[$first..$last] | ForEach-Object { $_.TrimEnd().Replace("$folder\", '').Replace($folder.Replace('\', '/') + '/', '') }
            Set-Content -LiteralPath $transcript -Value $clean -Encoding utf8
        }
        Pop-Location
    }
}

if ($failures.Count) { throw ($failures -join [Environment]::NewLine) }

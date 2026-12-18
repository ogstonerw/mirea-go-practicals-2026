param(
    [Parameter(Mandatory)]
    [ValidateSet('run', 'build', 'test')]
    [string]$Action
)

Push-Location -LiteralPath $PSScriptRoot
try {
    switch ($Action) {
        'run' { go run ./cmd/server }
        'build' { go build -o pz3-http.exe ./cmd/server }
        'test' { go test ./... }
    }
    exit $LASTEXITCODE
} finally {
    Pop-Location
}

$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$python = '..\card-generator\model_module\.venv\Scripts\python.exe'
if ($env:CARD_PROJECT) {
    $python = Join-Path $env:CARD_PROJECT 'model_module\.venv\Scripts\python.exe'
}
if (!(Test-Path $python)) { throw "Python not found: $python" }

go build -buildvcs=false -o bin/book.exe ./cmd/app
if ($LASTEXITCODE) { throw 'Go build failed' }

$previous = $env:BOOK_ONLY
$env:BOOK_ONLY = '1'
$ocr = Start-Process -FilePath $python -ArgumentList '-B -X utf8 ocr_server.py' -WindowStyle Hidden -PassThru
try {
    for ($i=0; $i -lt 90; $i++) {
        if ($ocr.HasExited) { throw 'OCR failed. Run ocr_server.py separately to see details.' }
        $client = [Net.Sockets.TcpClient]::new()
        try {
            if ($client.ConnectAsync('127.0.0.1',8090).Wait(500)) { break }
        } catch { } finally { $client.Dispose() }
        Start-Sleep -Milliseconds 500
    }
    if ($i -eq 90) { throw 'OCR startup timeout' }
    Write-Host 'http://127.0.0.1:8080/'
    & .\bin\book.exe
} finally {
    $env:BOOK_ONLY = $previous
    if (!$ocr.HasExited) { Stop-Process -Id $ocr.Id }
}


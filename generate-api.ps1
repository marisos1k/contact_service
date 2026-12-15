$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    if (!(Get-Command protoc-gen-openapiv2 -ErrorAction SilentlyContinue)) {
        go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@v2.26.3
        if ($LASTEXITCODE) { throw 'Cannot install protoc-gen-openapiv2' }
    }

    protoc -Iapi --go_out=paths=source_relative:internal/pb --go-grpc_out=paths=source_relative:internal/pb --grpc-gateway_out=paths=source_relative:internal/pb --openapiv2_out=grpc_api_configuration=api/contacts/swagger.yaml,allow_merge=true,merge_file_name=contacts:internal/bootstrap api/contacts/contacts.proto
    if ($LASTEXITCODE) { throw 'Error generating API' }

    $path = 'internal/bootstrap/contacts.swagger.json'
    $spec = Get-Content $path -Raw -Encoding UTF8 | ConvertFrom-Json
    $spec.info.title = 'Контакты'
    $spec.info.version = '1.0'
    $spec.info | Add-Member description 'Запросы выполняются в базе приложения. Для проверки начните с GET /contacts.'
    $spec.definitions.v1CreateContactRequest | Add-Member example ([ordered]@{name='Анна Смирнова';phone='79990001122';email='anna@example.com';company='Альфа';position='Инженер'})
    $spec.definitions.v1CheckDuplicateRequest | Add-Member example (@{phone='79990001122'})
    $spec.definitions.v1CreateContactRequest | Add-Member required @('name','phone')
    $spec.definitions.v1CheckDuplicateRequest | Add-Member required @('phone')
    [IO.File]::WriteAllText((Resolve-Path $path).Path, ($spec | ConvertTo-Json -Depth 40), [Text.UTF8Encoding]::new($false))
    protoc -Iapi/imports -Iapi --go_out=paths=source_relative:internal/cardimport/pb --go-grpc_out=paths=source_relative:internal/cardimport/pb --grpc-gateway_out=paths=source_relative:internal/cardimport/pb --openapiv2_out=internal/bootstrap api/imports/imports.proto
    if ($LASTEXITCODE) { throw 'Error generating imports API' }
    $path = 'internal/bootstrap/imports.swagger.json'
    $spec = Get-Content $path -Raw -Encoding UTF8 | ConvertFrom-Json
    $spec.info.title = 'Импорт визиток'
    $spec.info.version = '1.0'
    [IO.File]::WriteAllText((Resolve-Path $path).Path, ($spec | ConvertTo-Json -Depth 40), [Text.UTF8Encoding]::new($false))
} finally {
    Pop-Location
}

SHELL := cmd.exe
PS := powershell.exe
ifneq ($(wildcard C:/Windows/Sysnative/WindowsPowerShell/v1.0/powershell.exe),)
PS := C:/Windows/Sysnative/WindowsPowerShell/v1.0/powershell.exe
endif

.PHONY: run build contact import up down topics test stop

RUN_SERVICES = $$ErrorActionPreference = 'Stop'; \
    $$apps = @(); Remove-Item bin/.stop -ErrorAction SilentlyContinue; \
    try { \
        foreach ($$service in @(@{name='app'; port=8080; route='/contacts'}, @{name='import'; port=8082; route='/imports'})) { \
            $$url = 'http://127.0.0.1:' + $$service.port; \
            $$listeners = [Net.NetworkInformation.IPGlobalProperties]::GetIPGlobalProperties().GetActiveTcpListeners(); \
            if ($$listeners.Port -contains $$service.port) { \
                $$spec = Invoke-RestMethod ($$url+'/swagger.json') -TimeoutSec 3; \
                if (!$$spec.swagger -or !$$spec.paths.($$service.route)) { throw ('Port is busy: '+$$service.port) }; \
                Write-Host ('Already running: '+$$url+'/docs/'); \
                continue \
            }; \
            $$apps += Start-Process -FilePath ('./bin/'+$$service.name+'.exe') -NoNewWindow -PassThru \
        }; \
        while ($$apps.Count -and !(Test-Path bin/.stop)) { \
            foreach ($$app in $$apps) { if ($$app.HasExited) { throw 'Service stopped. Check the log above.' } }; \
            Start-Sleep -Milliseconds 300 \
        } \
    } finally { \
        foreach ($$app in $$apps) { if (!$$app.HasExited) { $$app.Kill() } } \
    }

run: build
	@$(PS) -NoProfile -Command "$(RUN_SERVICES)"

build:
	go build -o bin/ ./cmd/app ./cmd/import

contact:
	go run ./cmd/app

import:
	go run ./cmd/import

up:
	docker compose up -d redis kafka kafka-ui

down:
	docker compose stop kafka-ui kafka redis

topics:
	docker compose exec -T kafka /opt/kafka/bin/kafka-topics.sh --bootstrap-server localhost:9092 --create --if-not-exists --topic contact.create.requested --partitions 1 --replication-factor 1
	docker compose exec -T kafka /opt/kafka/bin/kafka-topics.sh --bootstrap-server localhost:9092 --create --if-not-exists --topic contact.create.completed --partitions 1 --replication-factor 1

test:
	go test ./...

stop:
	@if exist bin (type nul > bin\.stop)

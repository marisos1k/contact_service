# Электронная визитница

Contact Service хранит контакты в PostgreSQL и кеширует их в Redis. Card Import Service принимает визитки и хранит историю импорта в отдельной базе. У каждого сервиса свой REST-вход через grpc-gateway и свой Swagger.

## Обычный запуск в Windows

Если PostgreSQL, Kafka и Redis уже работают, открой PowerShell и выполни

```powershell
cd D:\cards_service
make run
```

Команда собирает оба приложения в `bin`, запускает их и выводит логи в один терминал. Если контейнеры остановлены, перед запуском выполни `make up` и дождись готовности Kafka.

| Сервис | Интерфейс | gRPC |
| --- | --- | --- |
| Contact Service | [Swagger](http://127.0.0.1:8080/docs/) | 50051 |
| Card Import Service | [Swagger](http://127.0.0.1:8082/docs/) | 50052 |
| Kafka UI | [Топики и сообщения](http://127.0.0.1:8081/) | — |

Для остановки приложений выполни `make stop` из корня проекта во втором терминале. Сервисы, запущенные отдельно через `go run`, останови в их терминалах с помощью Ctrl+C.

## Первый запуск

1. Установи Go версии из `go.mod` (1.27.1), GNU Make, Docker Desktop с Compose и PostgreSQL. Запусти Docker Desktop и PostgreSQL.
2. В pgAdmin создай базы `contacts` и `import`, если их ещё нет. Таблицы создаются при запуске сервисов.
3. Проверь в `config.yaml` параметры подключения к PostgreSQL, включая логин и пароль. По умолчанию используется порт 5432. Имя базы контактов задаёт `database.name`, для импорта используется `import`.
4. В корне проекта выполни `make up`. Команда запускает Redis (6379), Kafka (9092) и Kafka UI (8081). PostgreSQL запускается отдельно.
5. Когда брокер появится в Kafka UI, выполни `make topics`. Уже существующие топики сохранятся.
6. Выполни `make run`.

Оба приложения читают `config.yaml` из текущей папки. Для другого файла задай `$env:configPath = 'D:\cards_service\config.yaml'` перед запуском.

## Команды

| Команда | Действие |
| --- | --- |
| `make run` | Собрать и запустить оба приложения |
| `make stop` | Остановить приложения, запущенные через make run |
| `make contact` | Запустить только Contact Service |
| `make import` | Запустить только Card Import Service |
| `make up` | Запустить контейнеры Redis, Kafka и Kafka UI |
| `make topics` | Создать недостающие топики |
| `make down` | Остановить эти три контейнера без удаления данных |
| `make build` | Собрать приложения в bin |


## Если Kafka не запускается

Если в `docker logs kafka` есть `AccessDeniedException` при записи `bootstrap.checkpoint.tmp`, исправь владельца каталога данных для контейнера из этого проекта.

```powershell
docker compose stop kafka kafka-ui
docker compose run --rm --no-deps --user 0:0 --entrypoint chown kafka 1000:1000 /kafka/kraft-combined-logs
make up
```


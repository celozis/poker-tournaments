# Турниры по спортивному покеру


Подготовка

```powershell
$f = "deploy/docker-compose.yml"
docker compose -f $f up -d --wait tournament-db rating-db redis kafka
Get-Content migrations/001_tournament.sql,migrations/003_outbox.sql | docker compose -f $f exec -T tournament-db psql -U app -d tournament -v ON_ERROR_STOP=1 -1 -f -
Get-Content migrations/002_rating.sql,migrations/004_processed.sql | docker compose -f $f exec -T rating-db psql -U app -d rating -v ON_ERROR_STOP=1 -1 -f -
docker compose -f $f exec -T kafka /opt/kafka/bin/kafka-topics.sh --bootstrap-server kafka:9094 --create --if-not-exists --topic tournament.finished --partitions 1 --replication-factor 1
```


Запуск

```powershell
docker compose -f deploy/docker-compose.yml up -d --build
```

 Swagger UI - http://127.0.0.1:8080/docs/index.html

Тесты из корня проекта

```powershell
go test -count=1 ./...
go test -cover ./...
```

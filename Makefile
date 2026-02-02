# Переменные
APP_NAME=finance-tracker

# Запустить проект (сборка + запуск в фоне)
run:
	docker compose up -d --build

# Остановить проект
stop:
	docker compose stop

# Удалить контейнеры и сеть (данные в БД останутся)
down:
	docker compose down

# Удалить вообще всё (включая данные базы) - осторожно!
clean:
	docker compose down -v

# Посмотреть логи приложения
logs:
	docker compose logs -f app

# Посмотреть логи базы
logs-db:
	docker compose logs -f db

# Запустить тесты (когда напишем)
test:
	go test ./...

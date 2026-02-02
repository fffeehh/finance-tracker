package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fffeehh/finance-tracker/internal/service"
	"github.com/fffeehh/finance-tracker/internal/transport/rest"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose"
)

func main() {
	// 1. Формируем строку подключения
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "secret")
	dbname := getEnv("DB_NAME", "finance")
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", user, password, host, port, dbname)


	// 2. Подключаемся (создаем пул)
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	
	// Делаем запрос к БД чтобы проверить работоспособность. Если что-то не так, узнаем здесь, заранее
	if err := pool.Ping(context.Background()); err != nil {
		fmt.Fprintf(os.Stderr, "Unable to ping database: %v\n", err)
		os.Exit(1)
	}

	// goose использует стандартный интерфейс из database/sql, а pgх, с помощью которого создан pool
	// не использует его. Поэтому нам необходимо адаптировать интерфейсы. 
	// В итоге мы получим объект *sql.DB, который перенаправляет все запросы в пул pgx
	db := stdlib.OpenDBFromPool(pool)
	
	// У разных СУБД свой диалект SQL, поэтому нам необходимо выбрать нужный диалект для корректной работы goose
	if err := goose.SetDialect("postgres"); err != nil {
		fmt.Printf("goose error: %v\n", err)
		os.Exit(1)
	}

	// Запуск миграций. Передаем адаптер для БД и имя директории, в которой лежат файлы .sql с миграциями
	if err := goose.Up(db, "migrations"); err != nil {
		fmt.Printf("goose error: %v\n", err)
		os.Exit(1)
	}

	// Закрываем адаптер
	if err := db.Close(); err != nil {
		fmt.Printf("error closing stdlib db: %v\n", err)
		os.Exit(1)
	}

	
/* ---- Код без миграций БД ----

	// 3. Создаем таблицу
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS transactions (
		id SERIAL PRIMARY KEY,
		amount DOUBLE PRECISION,
		category TEXT,
		date TEXT
	);
	`
	// Exec используется для запросов, которые не возвращают строки данных (CREATE, INSERT, UPDATE)
	_, err = pool.Exec(context.Background(), createTableSQL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to crate table: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Connected to DB and table ensured!") 
*/ 

	// 4. Инициализируем слои
	svc := service.NewTransactionService(pool)
	handler := rest.NewHandler(svc)

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Post("/transactions", handler.CreateTransaction)
	r.Get("/transactions/{id}", handler.GetTransaction)

	// Создаем объект сервера. Теперь сервер будет запускаться с помощью переменной,
	// чтобы мы могли остановить его.
	// http.ListenAndServe запускает сервер и блокирует программу, а мы не имеем доступ к самому объекту сервера
	srv := &http.Server{
		Addr: ":8080",
		Handler: r,
	}

	// Запускаем сервер в отдельной горутине, чтобы сама наша программа могла пойти дальше
	// и ждать сигнал выключения
	go func() {
		fmt.Println("Server is running on :8080")
		// команда Shutdown возвращает ошибку ErrServerClosed, но мы не должны выбрасывать ошибку
		// в этом случае, поэтому делаем проверку
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("listen: %s\n", err)
		}
	}()

	// Создаем канал для получение сигналов на выключение программы
	quit := make(chan os.Signal, 1)
	// Благодаря этой строке ОС не будет убивать программу, а будет отправлять сообщение в канал quit
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	// Ждем сигнал о выключении. В этот канал поступят сигналы только те, которые мы написали в предыдущей 
	// строке. Таким образом, при получении любого из них, код продолжит свое выполнение.
	<-quit
	fmt.Println("\nShutting down server...")

	// Создаем контекст, благодаря которому мы даем 5 секунд серверу на выполнение оставшихся запросов
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Метод Shutdown закрыват порт srv, выключает сервер, если пользователей нет, а если есть, то ждет 
	// время, которое указано в контексте
	if err := srv.Shutdown(ctx); err != nil {
		fmt.Printf("Server forced to shutdown: %v\n", err)
	}

	// В последнюю очередь, когда все пользователи обработаны, а сервер выключен, мы отключаемся от БД
	pool.Close()
	fmt.Println("Server exiting")
}

// Функция для получения переменных окружения
func getEnv(key, fallback string) string {
	// os.LookupEnv ищет переменную в системе.
	// Возвращает value (значение) и exists (true, если переменная анйдена)
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	// Если переменной нет, возвращаем запасной вариант
	return fallback
}

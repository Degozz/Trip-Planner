package postgres // файл для настройки подкючения (соединения) к БД PostgreSQL.

import (
	"context" // пакет для управления временем жизни операций.
	"errors"  // пакет для обработки ошибок.
	"fmt"

	"github.com/jackc/pgx/v5"         // pgx ==> это драйвер для работы с PostgreSQL.
	"github.com/jackc/pgx/v5/pgconn"  // низкоуровневые примитивы подключения.
	"github.com/jackc/pgx/v5/pgxpool" // pgxpool ==> пул соединений с БД.
)

// Структура ConnectionData для хранения параметров подключения к PostgreSQL:
type ConnectionData struct {
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Host     string `yaml:"host"`
	Port     uint16 `yaml:"port"`
	DBName   string `yaml:"database"`
	SSLMode  string `yaml:"sslmode"` // изначально здесь была опечатка ==> `yaml:"sllmode"`
}

// Структура DB для управления подключением и выполнением SQL-запросов:
type DB struct {
	pool *pgxpool.Pool // оболочка над пулом соединений.
}

// Функция Connect для установления соединения с PostgreSQL и возврата структуры DB:
func Connect(ctx context.Context, cfg *ConnectionData) (*DB, error) {
	if cfg == nil { // если пусто, то...
		return nil, errors.New("connection data is empty") // ошибка, данные данные для подключения пусты.
	}

	connString := fmt.Sprintf("user=%s password='%s' host=%s port=%d dbname=%s sslmode=%s", //формируем строки подключения.
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName, cfg.SSLMode)

	pool, err := pgxpool.New(ctx, connString) //создаём пул соединений через pgxpool.New(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to postgres: %w", err)
	}

	if err := pool.Ping(ctx); err != nil { // проверяем доступность БД через pool.Ping(ctx)
		return nil, fmt.Errorf("failed to ping postgres: %w", err)
	}

	return &DB{pool: pool}, nil // возврат структуры DB с заполненным pool
}

// Все функции ниже — это методы структуры, привязанные к конкретной структуре DB

// Закрывает пул соединений
func (db *DB) Close() {
	if db == nil || db.pool == nil {
		return
	}
	db.pool.Close()
}

// Возвращает внутренний пул соединений
func (db *DB) GetPool() *pgxpool.Pool {
	if db == nil {
		return nil
	}
	return db.pool
}

// Выполняет SQL-запрос, который не возвращает строки:
func (db *DB) Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error) { // pgconn.CommandTag — метаданные о выполнении (например, количество затронутых строк).
	return db.pool.Exec(ctx, query, args...) // ctx — контекст (для тайм-аутов); query — SQL-запрос; args — параметры запроса (защита от SQL-инъекций).
}

// Выполняет запрос, возвращающий несколько строк:
func (db *DB) Query(ctx context.Context, query string, args ...any) (pgx.Rows, error) { // pgx.Rows — итератор по строкам результата.
	return db.pool.Query(ctx, query, args...)
}

// Выполняет запрос, возвращающий одну строку (или ни одной):
func (db *DB) QueryRow(ctx context.Context, query string, args ...any) pgx.Row { // pgx.Row — объект для сканирования одной строки.
	return db.pool.QueryRow(ctx, query, args...)
}

package service // промежуточный слой (бизнес‑слой) между HTTP‑обработчиками Echo и пакетом trips (структура Repo, файл data.go).

import (
	"trip-planner/internal/trips"
	"trip-planner/pkg/postgres"

	"github.com/labstack/echo/v4" // веб‑фреймворк Echo для создания высокопроизводительных веб-серверов, API и микросервисов
)

// Здесь задаём константы ошибок:
const (
	InvalidParams       = "invalid params" // неверные входные параметры.
	InternalServerError = "internal error" // внутренняя ошибка сервера.
)

// Структура Service для хранения ссылкок на:
type Service struct {
	db       *postgres.DB // пакет postgres -> структура DB (connector.go), в котором мы определили подкючение к БД PostgreSQL.
	logger   echo.Logger  // пакет logs -> функция Logger (logger.go), в котором мы записываем логи.
	tripRepo *trips.Repo  // пакет trips -> структура Repo (data.go), в котором мы изолировали логику работы с БД PostgreSQL.

}

// Функция-конструктор NewService создаёт новый экземпляр структуры Service:
func NewService(db *postgres.DB, logger echo.Logger) *Service {
	svc := &Service{
		db:     db,
		logger: logger,
	}
	svc.initRepositories(db) // вызывает initRepositories(db) для инициализации репозиториев.

	return svc // возвращает готовую структуру *Service
}

// Метод initRepositories для структуры Service:
func (s *Service) initRepositories(db *postgres.DB) {
	s.tripRepo = trips.NewRepo(db) // создаёт экземпляр trips.Repo (переменная структуры Service) через trips.NewRepo(db)
}

// Пока можно не вдаваться в то что ниже

// Структура Response для ответа API:
type Response struct {
	Object       any    `json:"object,omitempty"` // поле для данных (например, список поездок, одна поездка). Помечено omitempty — не будет в JSON, если nil.
	ErrorMessage string `json:"error,omitempty"`  // сообщение об ошибке. Также omitempty — отсутствует в JSON, если пусто.
}

// Метод Error для структуры Response:
func (r *Response) Error() string {
	return r.ErrorMessage // Простой геттер: возвращает текст ошибки из поля ErrorMessage. Может использоваться для логирования или дальнейшей обработки.
}

// Метод NewError для структуры Response, который формирует стандартный ответ на ошибку:
func (s *Service) NewError(err string) (int, *Response) {
	return 400, &Response{ErrorMessage: err} // возвращает HTTP‑статус 400 Bad Request. Создаёт объект Response с указанным сообщением об ошибке (err).
}

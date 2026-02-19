package trips // в этом файле мы изолируем логику работы с БД PostgreSQL.

// ВНИМАНИЕ НА СТРОКИ 43, 44

import (
	"context" // пакет для управления временем жизни операций.
	"trip-planner/internal/models"
	"trip-planner/pkg/postgres"
)

// Структура Repo для хранения ссылки на файл postgres (connector.go), в котором мы определили подкючение к БД PostgreSQL:
type Repo struct {
	db *postgres.DB // ссылаемся на пакет postgres (connector.go) и имя структуры DB
}

// Функция-конструктор NewRepo создаёт экземпляр структуры Repo, принимая уже настроенное соединение с БД в файле postgres (connector.go).
func NewRepo(db *postgres.DB) *Repo {
	return &Repo{db: db}
}

// Все функции ниже — это методы структуры, привязанные к конкретной структуре Repo.

// RGetTripById — получить поездку по ID [GET]:
func (r *Repo) RGetTripById(ctx context.Context, id int64) (*models.Trip, error) {
	var t models.Trip // переменная t ссылается на файл storage.go (пакет models, структура Trip)
	// Кидаем SQL-запрос к БД PostgreSQL, используя переменные структуры Trip из файла storage.go:
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, title, city, start_date, end_date, created_at, updated_at, deleted_at
		FROM trips
		WHERE id = $1 AND deleted_at IS NULL
	`, id).Scan(
		&t.ID, &t.UserID, &t.Title, &t.City, &t.StartDate, &t.EndDate,
		&t.CreatedAt, &t.UpdatedAt, &t.DeletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// RCreateTrip — создать поездку [POST]:
func (r *Repo) RCreateTrip(ctx context.Context, trip *models.Trip) error {
	// created_at/updated_at лучше ставить на стороне БД (DEFAULT now(), trigger),     <== ПОПРОБУЙ СДЕЛАТЬ.
	// но если у тебя пока без триггеров — вернём поля через RETURNING.				   <==
	return r.db.QueryRow(ctx, `
		INSERT INTO trips (user_id, title, city, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at, deleted_at
	`,
		trip.UserID, trip.Title, trip.City, trip.StartDate, trip.EndDate,
	).Scan(&trip.ID, &trip.CreatedAt, &trip.UpdatedAt, &trip.DeletedAt)
}

// RUpdateTrip — обновить поездку (title/city/start_date/end_date) [PATCH/PUT]:
func (r *Repo) RUpdateTrip(ctx context.Context, trip *models.Trip) error {
	// Обновляем только не удалённые
	return r.db.QueryRow(ctx, `
		UPDATE trips
		SET title = $2,
		    city = $3,
		    start_date = $4,
		    end_date = $5,
		    updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING user_id, created_at, updated_at, deleted_at
	`,
		trip.ID, trip.Title, trip.City, trip.StartDate, trip.EndDate,
	).Scan(&trip.UserID, &trip.CreatedAt, &trip.UpdatedAt, &trip.DeletedAt)
}

// RDeleteTrip — удалить поездку (soft delete) [DELETE]:
func (r *Repo) RDeleteTrip(ctx context.Context, id int64) error {
	_, err := r.db.Exec(ctx, `
		UPDATE trips
		SET deleted_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`, id)
	return err
}

// RListTrips — список поездок (CRUD обычно включает LIST) [GET?]:
func (r *Repo) RListTrips(ctx context.Context, userID int64, page, limit int) ([]models.Trip, error) {
	if limit <= 0 {
		limit = 20
	}
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, title, city, start_date, end_date, created_at, updated_at, deleted_at
		FROM trips
		WHERE user_id = $1 AND deleted_at IS NULL
		ORDER BY start_date DESC, id DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	trips := make([]models.Trip, 0, limit)
	for rows.Next() {
		var t models.Trip
		if err := rows.Scan(
			&t.ID, &t.UserID, &t.Title, &t.City, &t.StartDate, &t.EndDate,
			&t.CreatedAt, &t.UpdatedAt, &t.DeletedAt,
		); err != nil {
			return nil, err
		}
		trips = append(trips, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return trips, nil
}

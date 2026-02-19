package service

import (
	"net/http" // библиотека для работы с протоколом HTTP.
	"strconv"  //пакет для преобразования строк в другие типы
	"trip-planner/internal/models"

	"github.com/labstack/echo/v4" // веб‑фреймворк Echo для создания высокопроизводительных веб-серверов, API и микросервисов
)

// Метод CreateTrip для структуры Service (файл service.go):
func (s *Service) CreateTrip(c echo.Context) error { // (c echo.Context) — контекст HTTP‑запроса от Echo (содержит параметры, тело запроса и т. д.).
	var trip models.Trip // переменная trip ссылается на файл storage.go (пакет models, структура Trip)
	err := c.Bind(&trip) // c.Bind(&trip) — парсинг тела запроса: считывает JSON из тела запроса и заполняет структуру models.Trip (файл storage.go).
	if err != nil {
		s.logger.Error(err)
		return c.JSON(s.NewError(InvalidParams))
	}

	repo := s.tripRepo
	err = repo.RCreateTrip(c.Request().Context(), &trip)
	if err != nil {
		s.logger.Error(err)
		return c.JSON(s.NewError(InternalServerError))
	}

	return c.String(http.StatusOK, "Ok")
}

func (s *Service) GetTrip(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		s.logger.Error(err)
		return c.JSON(s.NewError(InvalidParams))
	}

	repo := s.tripRepo
	trip, err := repo.RGetTripById(c.Request().Context(), int64(id))
	if err != nil {
		s.logger.Error(err)
		return c.JSON(s.NewError(InternalServerError))
	}

	return c.JSON(http.StatusOK, Response{Object: trip})
}

func (s *Service) UpdateTrip(c echo.Context) error {
	var trip models.Trip
	err := c.Bind(&trip)
	if err != nil {
		s.logger.Error(err)
		return c.JSON(s.NewError(InvalidParams))
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		s.logger.Error(err)
		return c.JSON(s.NewError(InvalidParams))
	}
	trip.ID = int64(id)

	repo := s.tripRepo
	err = repo.RUpdateTrip(c.Request().Context(), &trip)
	if err != nil {
		s.logger.Error(err)
		return c.JSON(s.NewError(InternalServerError))
	}

	return c.String(http.StatusOK, "Ok")
}

func (s *Service) DeleteTrip(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		s.logger.Error(err)
		return c.JSON(s.NewError(InvalidParams))
	}

	repo := s.tripRepo
	err = repo.RDeleteTrip(c.Request().Context(), int64(id))
	if err != nil {
		s.logger.Error(err)
		return c.JSON(s.NewError(InternalServerError))
	}

	return c.String(http.StatusOK, "Ok")
}

func (s *Service) ListTrips(c echo.Context) error {
	// Парсинг параметров
	userIDStr := c.QueryParam("user_id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		s.logger.Error(err)
		return c.JSON(s.NewError(InvalidParams))
	}

	pageStr := c.QueryParam("page")
	limitStr := c.QueryParam("limit")

	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)

	// Вызов метода репозитория
	trips, err := s.tripRepo.RListTrips(c.Request().Context(), userID, page, limit)
	if err != nil {
		s.logger.Error(err)
		return c.JSON(s.NewError(InternalServerError))
	}

	return c.JSON(http.StatusOK, Response{Object: trips})
}

//"status": "success"

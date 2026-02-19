package logs // файл для записи логов.

import (
	"os" // пакет для работы с файловой системой (создание/открытие файла логов).

	"github.com/labstack/gommon/log" //  Библиотека для логирования с расширенными возможностями.
)

// Функция для создания и настройки экземпляра логгера.
func NewLogger(writeToFile bool) *log.Logger {
	// Настраиваем логгер для записи в файл:
	logger := log.New("dict") // создаётся новый логгер с именем "dict"
	if writeToFile {          // если writeToFile — true:
		logFile, err := os.OpenFile("app.log", os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0666) // то создаем файл app.log для записи логов:
		if err != nil {                                                                  // если writeToFile — false,
			panic(err)
		}

		logger.SetOutput(logFile) // то логи будут записывться в стандартный вывод (stdout)
	}
	// os.O_TRUNC — очищает файл, если он существует.
	// os.O_CREATE — создаёт файл, если его нет.
	// os.O_WRONLY — открывает только для записи.
	// 0666 — права доступа (чтение/запись для всех).

	// Настройка уровня логирования:
	logger.SetLevel(log.INFO) // Устанавливается уровень логирования INFO, где также есть такие уровни логирования: DEBUG, WARN, ERROR.

	// Настройка формата заголовка:
	logger.SetHeader("${time_rfc3339} ${level} ${short_file}:${line} ${message}")
	// ${time_rfc3339} — время в формате RFC 3339 (например, 2024-05-20T12:34:56Z).
	// ${level} — уровень логирования (INFO, ERROR и т.д.).
	// ${short_file} — имя файла, где вызван логгер.
	// ${line} — номер строки в файле.
	// ${message} — текст сообщения.

	// Пример логирования:
	logger.Info("Application started") // выводится сообщение Application started с уровнем INFO.

	// Возврат настроенного логгера:
	return logger
}

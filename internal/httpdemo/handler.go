package httpdemo

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

type createTaskRequest struct {
	Title    string `json:"title"`
	Priority int    `json:"priority"`
}

func NewHandler(store *Store) http.Handler {
	mux := http.NewServeMux()

	// Проверка работы сервера
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(
			"Content-Type",
			"application/json; charset=utf-8",
		)

		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(map[string]string{
			"status": "ok",
		})
	})

	// Получение списка задач
	mux.HandleFunc("GET /tasks", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(
			"Content-Type",
			"application/json; charset=utf-8",
		)

		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(store.List())
	})

	// Создание новой задачи
	mux.HandleFunc("POST /tasks", func(w http.ResponseWriter, r *http.Request) {

		// Проверка Content-Type
		mediaType, _, err := mime.ParseMediaType(
			r.Header.Get("Content-Type"),
		)

		if err != nil || mediaType != "application/json" {
			http.Error(w, "Ожидается application/json", http.StatusUnsupportedMediaType)
			return
		}

		// Ограничение размера тела до 1 МиБ
		if r.ContentLength > 1<<20 {
			http.Error(w, "Слишком большое тело запроса", http.StatusRequestEntityTooLarge)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

		var input createTaskRequest

		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		// Чтение JSON
		if err := decoder.Decode(&input); err != nil {
			handleDecodeError(w, err)
			return
		}

		// Проверка отсутствия дополнительных данных
		var extra any

		if err := decoder.Decode(&extra); err != io.EOF {
			handleDecodeError(w, err)
			return
		}

		// Создание задачи
		task, err := store.Add(input.Title, input.Priority)

		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Отправка ответа
		w.Header().Set(
			"Content-Type",
			"application/json; charset=utf-8",
		)

		w.WriteHeader(http.StatusCreated)

		json.NewEncoder(w).Encode(task)
	})

	return mux
}

// Обработка ошибок JSON
func handleDecodeError(w http.ResponseWriter, err error) {
	var maxBytesError *http.MaxBytesError

	if errors.As(err, &maxBytesError) {
		http.Error(
			w,
			"Слишком большое тело запроса",
			http.StatusRequestEntityTooLarge,
		)
		return
	}

	http.Error(w, "Некорректный JSON", http.StatusBadRequest)
}

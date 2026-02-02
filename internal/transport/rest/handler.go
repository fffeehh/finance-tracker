package rest

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/fffeehh/finance-tracker/internal/domain"
	"github.com/fffeehh/finance-tracker/internal/service"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service *service.TransactionService
}

func NewHandler(s *service.TransactionService) *Handler {
	return &Handler{
		service: s,
	}
}

func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var transaction domain.Transaction

	err := json.NewDecoder(r.Body).Decode(&transaction)
	if err != nil {
		// Отправляем ошибку клиенту
		http.Error(w, "Bad request", http.StatusBadRequest)
		// В конце обязательно пишем return, чтобы функция заканчивалась, если вылезла ошибка. 
		// Если return не писать, по функция продолжит выполняться, но зачем это нужно, если есть ошибка?
		return
	}
	createdTransaction, err := h.service.Save(transaction)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	
	// .Header() - позволяет получить доступ к словарю заголовков, которые хотим отправить
	// .Set("Key", "Value") - Метод словаря заголовков. Устанавливаем значение Value для ключа Key.
	// То есть, в данной строчки мы явно указываем браузеру, что посылаем json, а не текст, например.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)


	// создаем объект-Encoder, который записывает все в поток w. 
	// Затем с помощью .Encode() отдаем ему данные createdTransaction, которые он превращает в json и пишет в поток w. 
	// В http-хендлерах всегда необходимо использоать Encode и Decode, а не Marshal, это стандарт.
	err = json.NewEncoder(w).Encode(createdTransaction)
	if err != nil {
		fmt.Printf("ошибка отправки json: %v", err)
		return
	}
	
}

func (h *Handler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Некорректный id. Введите число", http.StatusBadRequest)
		return
	}

	var transaction domain.Transaction
	transaction, err = h.service.GetByID(id)
	if err != nil {
		if errors.Is(err, domain.ErrorNotFound) {
			http.Error(w, "транзакция не найдена", http.StatusNotFound)
			return
		}
		http.Error(w, "ошибка сервера", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(transaction)
	if err != nil {
		fmt.Printf("ошибка отправки json: %v", err)
		return
	}
}

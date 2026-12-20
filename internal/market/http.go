package market

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"
)

func JSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, map[string]string{"error": message})
}

func DBError(w http.ResponseWriter, err error) {
	log.Println(err)
	Error(w, 503, "Не удалось выполнить запрос к базе")
}

func ValidUserID(id string) bool {
	if id == "" || strings.TrimSpace(id) != id || strings.ContainsRune(id, 0) {
		return false
	}
	return utf8.ValidString(id) && utf8.RuneCountInString(id) <= 100
}

func UserID(w http.ResponseWriter, r *http.Request) string {
	ids := r.URL.Query()["user_id"]
	if len(ids) == 1 && ValidUserID(ids[0]) {
		return ids[0]
	}
	Error(w, 400, "Укажите один user_id от 1 до 100 символов без пробелов по краям")
	return ""
}

func ReadJSON(w http.ResponseWriter, r *http.Request, value any) bool {
	body := http.MaxBytesReader(w, r.Body, 16*1024)
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		Error(w, 400, "Проверьте тело запроса")
		return false
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		Error(w, 400, "В теле запроса должен быть один объект JSON")
		return false
	}
	return true
}

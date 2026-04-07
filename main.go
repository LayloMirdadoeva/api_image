package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// 🔐 секретный ключ
const SECRET_KEY = "6KVaD#;u8qPY1WeG"

// структура ответа
type UploadResponse struct {
	URL string `json:"url"`
}

// функция генерации MD5
func generateMD5(data string) string {
	hash := md5.Sum([]byte(data))
	return hex.EncodeToString(hash[:])
}

// обработчик загрузки
func uploadHandler(w http.ResponseWriter, r *http.Request) {
	// только POST
	if r.Method != http.MethodPost {
		http.Error(w, "Только POST метод", http.StatusMethodNotAllowed)
		return
	}

	// лимит 10MB
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Ошибка парсинга", http.StatusBadRequest)
		return
	}

	// получаем файл
	file, handler, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "Файл не найден (ключ должен быть 'image')", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// 📌 получаем inputdate и sign
	inputDate := r.FormValue("inputdate")
	sign := r.FormValue("sign")

	if inputDate == "" || sign == "" {
		http.Error(w, "Нет inputdate или sign", http.StatusBadRequest)
		return
	}

	// ⏰ проверка времени (±5 минут)
	t, err := time.Parse(time.RFC3339, inputDate)
	if err != nil {
		http.Error(w, "Неверный формат даты (RFC3339)", http.StatusBadRequest)
		return
	}

	now := time.Now()
	diff := now.Sub(t)

	if diff > 5*time.Minute || diff < -5*time.Minute {
		http.Error(w, "Время запроса истекло", http.StatusUnauthorized)
		return
	}

	// 🔐 проверка подписи
	expectedSign := generateMD5(handler.Filename + inputDate + SECRET_KEY)

	if sign != expectedSign {
		http.Error(w, "Неверная подпись", http.StatusUnauthorized)
		return
	}

	// 🔒 проверка типа файла (ТОЛЬКО PNG)
	contentType := handler.Header.Get("Content-Type")
	if contentType != "image/png" {
		http.Error(w, "Разрешены только PNG изображения", http.StatusBadRequest)
		return
	}

	// создаём папку uploads если нет
	err = os.MkdirAll("uploads", os.ModePerm)
	if err != nil {
		http.Error(w, "Ошибка создания папки", http.StatusInternalServerError)
		return
	}

	// уникальное имя файла
	filename := fmt.Sprintf("%d_%s", time.Now().Unix(), handler.Filename)

	// создаём файл
	dst, err := os.Create("uploads/" + filename)
	if err != nil {
		http.Error(w, "Ошибка сохранения файла", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// копируем файл
	_, err = io.Copy(dst, file)
	if err != nil {
		http.Error(w, "Ошибка записи файла", http.StatusInternalServerError)
		return
	}

	// формируем URL
	url := fmt.Sprintf("http://localhost:8080/uploads/%s", filename)

	// ответ в JSON
	response := UploadResponse{
		URL: url,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	// endpoint загрузки
	http.HandleFunc("/upload", uploadHandler)

	// отдача файлов
	fs := http.FileServer(http.Dir("./uploads"))
	http.Handle("/uploads/", http.StripPrefix("/uploads/", fs))

	fmt.Println("🚀 Server started at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

package handlers

import (
	"ascii-art-web/art"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Обрабатываем GET-запрос и возвращаем HTML-страницу пользователю
func MainPage(w http.ResponseWriter, r *http.Request) {
	// Проверяем, не является ли запрос статическим файлом
	if strings.HasSuffix(r.URL.Path, ".css") ||
		strings.HasSuffix(r.URL.Path, ".js") ||
		strings.HasSuffix(r.URL.Path, ".png") ||
		strings.HasSuffix(r.URL.Path, ".jpg") ||
		strings.HasSuffix(r.URL.Path, ".jpeg") ||
		strings.HasSuffix(r.URL.Path, ".gif") ||
		strings.HasSuffix(r.URL.Path, ".ico") {
		StaticHandler(w, r)
		return
	}

	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	tmpl := template.Must(template.ParseFiles("html/index.html"))
	tmpl.Execute(w, nil)
}

// Обработчик статических файлов (CSS, JS)
func StaticHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Получаем путь к файлу
	filePath := r.URL.Path[1:] // Убираем ведущий слеш

	// Определяем MIME-тип по расширению файла
	ext := strings.ToLower(filepath.Ext(filePath))
	var contentType string

	switch ext {
	case ".css":
		contentType = "text/css; charset=utf-8"
	case ".js":
		contentType = "application/javascript; charset=utf-8"
	case ".html":
		contentType = "text/html; charset=utf-8"
	case ".txt":
		contentType = "text/plain; charset=utf-8"
	case ".ico":
		contentType = "image/x-icon"
	default:
		contentType = "application/octet-stream"
	}

	// Проверяем существование файла
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		fmt.Printf("File not found: %s\n", filePath)
		http.NotFound(w, r)
		return
	}

	// Читаем файл
	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Error reading file %s: %v\n", filePath, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	fmt.Printf("Serving file: %s with content-type: %s\n", filePath, contentType)

	// Устанавливаем правильный Content-Type
	w.Header().Set("Content-Type", contentType)
	w.Write(content)
}

// обрабатываем POST запрос
func EchoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "405 - Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// пытаемся получить данные по айди
	text := r.FormValue("text")
	format := r.FormValue("format")

	// проверяем что клиент действительно передал данные
	if text == "" || format == "" {
		http.Error(w, "400 - missing text or format", http.StatusBadRequest)
		return
	}

	bannerPath := "banners/" + format + ".txt"

	// читаем метаданные с файла по указанному адресу
	_, err := os.Stat(bannerPath)
	if err != nil {
		// возвращаем ошибку если файл не существует
		if os.IsNotExist(err) {
			http.Error(w, "404 - banner format not found", http.StatusNotFound)
			return
		}
		// возвращает ошибку если файл существует но по какой-то причине к нему нет доступа
		http.Error(w, "500 - internal server error", http.StatusInternalServerError)
		return
	}

	// создаем аски арт и проверяем корректность переданного текста
	asciiArt, err := art.GenerateAscii(text, format)
	if err != nil {
		http.Error(w, "400 - invalid input for ascii art", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(asciiArt))
}

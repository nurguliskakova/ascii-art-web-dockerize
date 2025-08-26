package main

import (
	"ascii-art-web/handlers"
	"fmt"
	"log"
	"net/http"
	"strings"
)

func main() {
	fmt.Println("Starting ASCII Art Generator server...")

	// Обработчик для статических файлов в папке html
	http.HandleFunc("/html/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("Static file request: %s\n", r.URL.Path)

		// Убираем префикс /html/ из пути
		filePath := strings.TrimPrefix(r.URL.Path, "/html/")

		// Определяем MIME-тип по расширению
		if strings.HasSuffix(filePath, ".css") {
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		} else if strings.HasSuffix(filePath, ".js") {
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		}

		// Читаем файл из папки html
		http.ServeFile(w, r, "html/"+filePath)
	})

	// Обработчик для favicon.ico
	http.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("Favicon request: %s\n", r.URL.Path)
		http.ServeFile(w, r, "favicon.ico")
	})

	// регистрируем функцию обработчика для всех остальных GET запросов
	http.HandleFunc("/", handlers.MainPage)

	// регистрируем функцию обработчика для маршрута /ascii-art (обработка текста от пользователя)
	http.HandleFunc("/ascii-art", handlers.EchoHandler)

	fmt.Println("Server starting on http://localhost:8080")

	// запускаем веб-сервер на порту 8080
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

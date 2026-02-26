package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// Index отдаёт HTML-страницу с формой загрузки файла
func Index(w http.ResponseWriter, r *http.Request) {

	// Разрешаем только GET для корневой страницы.
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Отправляем index.html из корня проекта
	http.ServeFile(w, r, "index.html")

}

// Upload принимает файл из формы, конвертирует его содержимое и сохраняет результат.
func Upload(w http.ResponseWriter, r *http.Request) {

	// Принимаем только POST-запросы
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Разбираем multipart-форму
	if err := r.ParseMultipartForm(0); err != nil {
		http.Error(w, "cannot parse form", http.StatusInternalServerError)
		return
	}

	// Забираем файл по имени поля формы
	src, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "cannot get file", http.StatusInternalServerError)
		return
	}
	defer src.Close()

	// Читаем содержимое файла
	data, err := io.ReadAll(src)
	if err != nil {
		http.Error(w, "cannot read file", http.StatusInternalServerError)
		return
	}

	input := string(data)

	// Конвертируем строку через пакет service
	result, err := service.Convert(input)
	if err != nil {
		http.Error(w, "caannot convert", http.StatusInternalServerError)
		return
	}

	ext := filepath.Ext(header.Filename)

	name := time.Now().UTC().String() + ext

	// Создаём локальный файл
	dst, err := os.Create(name)
	if err != nil {
		http.Error(w, "cannot create file", http.StatusInternalServerError)
		return
	}

	defer dst.Close()

	// Пишем результат в локаьный файл
	if _, err := dst.Write([]byte(result)); err != nil {
		http.Error(w, "cannot write file", http.StatusInternalServerError)
		return
	}

	// Отдаём результат как простой текст
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	// Пишем результат в HTTP-ответ
	if _, err := w.Write([]byte(result)); err != nil {

		http.Error(w, "cannot write response", http.StatusInternalServerError)
		return
	}

}

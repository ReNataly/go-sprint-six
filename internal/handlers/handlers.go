package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// Хендлер для главной страницы
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

// Хендлер для /upload
func UploadHandler(w http.ResponseWriter, r *http.Request) {

	err := r.ParseMultipartForm(10 << 20) // данные из формы, максимум 10MB
	if err != nil {
		http.Error(w, "Cannot parse form: "+err.Error(), http.StatusInternalServerError)
		return
	}

	file, header, err := r.FormFile("myFile") // получить файл
	if err != nil {
		http.Error(w, "File not found in form: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close() // закрыть файл

	fileData, err := io.ReadAll(file) // получить данные из файла
	if err != nil {
		http.Error(w, "Cannot read file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	content := string(fileData) // преобразовать байты в строку

	result, err := service.ConvMessage(content) // конвертируем
	if err != nil {
		http.Error(w, "Conversion error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	fileExt := filepath.Ext(header.Filename)
	fileTime := time.Now().UTC().Format("20060102_150405")
	Filename := fmt.Sprintf("result_%s%s", fileTime, fileExt)

	outputFile, err := os.Create(Filename) // создаем файл
	if err != nil {
		http.Error(w, "Cannot create result file", http.StatusInternalServerError)
		return
	}
	defer outputFile.Close() // закрываем файл

	_, err = outputFile.WriteString(result) // записываем результат в файл
	if err != nil {
		http.Error(w, "Cannot write to result file", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}

package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func Index(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func Upload(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(8 << 20)

	if err != nil {
		http.Error(w, "Invalid Form", http.StatusInternalServerError)
		return
	}

	file, header, err := r.FormFile("myFile")

	if err != nil {
		http.Error(w, "File not found", http.StatusInternalServerError)
		return
	}

	defer file.Close()

	data, err := io.ReadAll(file)

	if err != nil {
		http.Error(w, "Could not read file", http.StatusInternalServerError)
		return
	}

	result, err := service.Convert(string(data))

	if err != nil {
		http.Error(w, "Could not convert file", http.StatusInternalServerError)
		return
	}

	ext := filepath.Ext(header.Filename)
	output, err := os.CreateTemp(".", "result-*"+ext)

	if err != nil {
		http.Error(w, "Could not create file", http.StatusInternalServerError)
		return
	}

	_, err = output.WriteString(result)
	closeErr := output.Close()

	if err != nil || closeErr != nil {
		os.Remove(output.Name())
		http.Error(w, "Could not save file", http.StatusInternalServerError)
		return
	}

	fmt.Fprint(w, result)
}

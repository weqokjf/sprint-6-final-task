package server

import (
	"bytes"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestUpload(t *testing.T) {
	tests := []struct {
		file string
		name string
		want string
	}{
		{"test", "test", "ПРИВЕТ"},
		{"test12", "test12.txt", ".--. .-. .. .-- . -"},
	}

	app := New(log.Default())

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "..", tt.file))
			if err != nil {
				t.Fatal(err)
			}

			t.Chdir(t.TempDir())

			var body bytes.Buffer
			form := multipart.NewWriter(&body)

			file, err := form.CreateFormFile("myFile", tt.name)
			if err != nil {
				t.Fatal(err)
			}

			_, err = file.Write(data)
			if err != nil {
				t.Fatal(err)
			}

			err = form.Close()
			if err != nil {
				t.Fatal(err)
			}

			req := httptest.NewRequest(http.MethodPost, "/upload", &body)
			req.Header.Set("Content-Type", form.FormDataContentType())
			res := httptest.NewRecorder()

			app.HTTP.Handler.ServeHTTP(res, req)

			if res.Code != http.StatusOK || res.Body.String() != tt.want {
				t.Fatalf("статус %d, получили %q, ожидали %q", res.Code, res.Body.String(), tt.want)
			}

			files, err := os.ReadDir(".")
			if err != nil {
				t.Fatal(err)
			}
			if len(files) != 1 || filepath.Ext(files[0].Name()) != filepath.Ext(tt.name) {
				t.Fatalf("ожидали один файл с расширением %q", filepath.Ext(tt.name))
			}

			saved, err := os.ReadFile(files[0].Name())
			if err != nil {
				t.Fatal(err)
			}
			if string(saved) != tt.want {
				t.Fatalf("в файле %q, ожидали %q", saved, tt.want)
			}
		})
	}
}

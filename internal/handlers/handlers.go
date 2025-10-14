package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	data, err := os.ReadFile("index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

func UploadHandler(logger *log.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseMultipartForm(32 << 20)
		if err != nil {
			logger.Printf("Error parsing form: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		file, handler, err := r.FormFile("myFile")
		if err != nil {
			logger.Printf("Error retrieving file: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer file.Close()

		logger.Printf("Uploaded File: %s, Size: %d, MIME Header: %+v",
			handler.Filename, handler.Size, handler.Header)

		fileBytes, err := io.ReadAll(file)
		if err != nil {
			logger.Printf("Error reading file: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		fileContent := string(fileBytes)

		result, err := service.ConvertData(fileContent)
		if err != nil {
			logger.Printf("Error converting data: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		timestamp := time.Now().UTC().String()
		ext := filepath.Ext(handler.Filename)
		outputFilename := timestamp + ext

		outputFile, err := os.Create(outputFilename)
		if err != nil {
			logger.Printf("Error creating output file: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer outputFile.Close()

		_, err = outputFile.WriteString(result)
		if err != nil {
			logger.Printf("Error writing to output file: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		logger.Printf("Result saved to file: %s", outputFilename)

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "%s", result)
	}
}

package handlers

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/GoFishka/go-sprint6-service/internal/service"
)

func HtmlFormHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusBadRequest)
		return
	}

	htmlFile, err := os.OpenFile("./index.html", os.O_RDONLY, 044)
	if err != nil {
		http.Error(w, "Error opening file", http.StatusInternalServerError)
		return
	}

	defer htmlFile.Close()

	htmlContent, err := os.ReadFile("./index.html")
	if err != nil {
		http.Error(w, "Error reading file", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	w.Write(htmlContent)
}

func UploadFormHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusBadRequest)
		return
	}

	err := r.ParseMultipartForm(10 << 20)

	if err != nil {
		http.Error(w, "Error parsing form data", http.StatusBadRequest)
		return
	}

	file, handler, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Error retrieving the file", http.StatusBadRequest)
		return
	}

	defer file.Close()

	fileContent := make([]byte, handler.Size)
	_, err = file.Read(fileContent)
	if err != nil {
		http.Error(w, "Error reading file content", http.StatusInternalServerError)
		return
	}

	fileContentName := time.Now().UTC().String() + strings.ToLower(filepath.Ext(string(handler.Filename)))
	data := []byte(service.DetectConvert(string(fileContent)))

	//write data to file
	filePath := "./" + fileContentName
	fileConverted, err := os.Create(filePath)
	if err != nil {
		http.Error(w, "Error creating file", http.StatusInternalServerError)
		return
	}

	defer fileConverted.Close()

	_, err = fileConverted.Write(data)
	if err != nil {
		http.Error(w, "Error writing to file", http.StatusInternalServerError)
		return
	}

	/*
		// Set headers for file download
		w.Header().Set("Content-Disposition", "attachment; filename=\""+fileContentName+"\"")
		w.Header().Set("Content-Type", "text/plain")
		w.Write(data)
	*/

	// Set headers for file display
	w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

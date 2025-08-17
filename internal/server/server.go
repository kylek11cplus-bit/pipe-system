package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"github.com/kylek11cplus-bit/pipe-system/internal/models"
	"strconv"
)

// PipeServer представляет HTTP сервер для одной трубы
type PipeServer struct {
	pipe *models.Pipe
	mux  *http.ServeMux
}

// NewPipeServer создает новый сервер для трубы
func NewPipeServer(pipe *models.Pipe) *http.Server {
	ps := &PipeServer{
		pipe: pipe,
		mux:  http.NewServeMux(),
	}
	
	ps.setupRoutes()
	
	return &http.Server{
		Addr:    fmt.Sprintf(":%d", pipe.Port),
		Handler: ps.mux,
	}
}

// setupRoutes настраивает маршруты для сервера трубы
func (ps *PipeServer) setupRoutes() {
	ps.mux.HandleFunc("/files", ps.handleFiles)
	ps.mux.HandleFunc("/files/", ps.handleDownload)
}

// handleFiles обрабатывает запрос списка файлов
func (ps *PipeServer) handleFiles(w http.ResponseWriter, r *http.Request) {
	// Проверяем токен
	token := r.URL.Query().Get("token")
	if token != ps.pipe.Token {
		http.Error(w, "Неверный токен доступа", http.StatusUnauthorized)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	// Подготавливаем информацию о файлах
	type FileInfo struct {
		Name string `json:"name"`
		Size int64  `json:"size"`
	}

	files := make([]FileInfo, 0, len(ps.pipe.Files))
	for _, file := range ps.pipe.Files {
		files = append(files, FileInfo{
			Name: file.Name,
			Size: file.Size,
		})
	}

	response := struct {
		PipeName   string     `json:"pipe_name"`
		TotalFiles int        `json:"total_files"`
		TotalSize  int64      `json:"total_size"`
		Files      []FileInfo `json:"files"`
	}{
		PipeName:   ps.pipe.Name,
		TotalFiles: len(files),
		TotalSize:  ps.pipe.TotalSize(),
		Files:      files,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleDownload обрабатывает скачивание файла
func (ps *PipeServer) handleDownload(w http.ResponseWriter, r *http.Request) {
	// Проверяем токен
	token := r.URL.Query().Get("token")
	if token != ps.pipe.Token {
		http.Error(w, "Неверный токен доступа", http.StatusUnauthorized)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	// Извлекаем имя файла из URL
	fileName := r.URL.Path[7:] // убираем "/files/"
	if fileName == "" {
		http.Error(w, "Не указано имя файла", http.StatusBadRequest)
		return
	}

	// Ищем файл в трубе
	file := ps.pipe.GetFile(fileName)
	if file == nil {
		http.Error(w, "Файл не найден", http.StatusNotFound)
		return
	}

	// Проверяем существование файла на диске
	if _, err := os.Stat(file.Path); os.IsNotExist(err) {
		http.Error(w, "Файл недоступен на сервере", http.StatusNotFound)
		return
	}

	// Открываем файл
	f, err := os.Open(file.Path)
	if err != nil {
		http.Error(w, "Ошибка чтения файла", http.StatusInternalServerError)
		return
	}
	defer f.Close()

	// Устанавливаем заголовки для скачивания
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", file.Name))
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(file.Size, 10))

	// Передаем файл клиенту
	_, err = io.Copy(w, f)
	if err != nil {
		// Если ошибка произошла во время передачи, логируем её
		fmt.Printf("Ошибка передачи файла %s: %v\n", file.Name, err)
	}
}

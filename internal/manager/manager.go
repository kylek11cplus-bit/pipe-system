package manager

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"github.com/kylek11cplus-bit/pipe-system/internal/models"
	"github.com/kylek11cplus-bit/pipe-system/internal/server"
	"sync"
)

// Manager управляет всеми трубами
type Manager struct {
	pipes    map[string]*models.Pipe
	servers  map[string]*http.Server
	mu       sync.RWMutex
	dataFile string
	serverIP string
}

// NewManager создает новый менеджер труб
func NewManager(serverIP string) *Manager {
	m := &Manager{
		pipes:    make(map[string]*models.Pipe),
		servers:  make(map[string]*http.Server),
		serverIP: serverIP,
		dataFile: "pipes.json",
	}
	m.loadPipes()
	return m
}

// CreatePipe создает новую трубу
func (m *Manager) CreatePipe(name string, port int) (*models.Pipe, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Проверяем уникальность имени
	if _, exists := m.pipes[name]; exists {
		return nil, fmt.Errorf("труба с именем '%s' уже существует", name)
	}

	// Проверяем уникальность порта
	for _, pipe := range m.pipes {
		if pipe.Port == port {
			return nil, fmt.Errorf("порт %d уже используется трубой '%s'", port, pipe.Name)
		}
	}

	// Создаем новую трубу
	pipe := models.NewPipe(name, port, m.serverIP)
	m.pipes[name] = pipe

	// Запускаем HTTP сервер для трубы
	err := m.startPipeServer(pipe)
	if err != nil {
		delete(m.pipes, name)
		return nil, fmt.Errorf("не удалось запустить сервер: %v", err)
	}

	// Сохраняем в файл
	m.savePipes()
	return pipe, nil
}

// AddFile добавляет файл в трубу
func (m *Manager) AddFile(pipeName, filePath string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	pipe, exists := m.pipes[pipeName]
	if !exists {
		return fmt.Errorf("труба '%s' не найдена", pipeName)
	}

	// Проверяем существование файла
	info, err := os.Stat(filePath)
	if err != nil {
		return fmt.Errorf("файл не найден: %v", err)
	}

	fileName := filepath.Base(filePath)
	pipe.AddFile(fileName, filePath, info.Size())
	m.savePipes()
	return nil
}

// RemoveFile удаляет файл из трубы
func (m *Manager) RemoveFile(pipeName, fileName string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	pipe, exists := m.pipes[pipeName]
	if !exists {
		return fmt.Errorf("труба '%s' не найдена", pipeName)
	}

	if !pipe.RemoveFile(fileName) {
		return fmt.Errorf("файл '%s' не найден в трубе", fileName)
	}

	m.savePipes()
	return nil
}

// GetPipe возвращает трубу по имени
func (m *Manager) GetPipe(name string) *models.Pipe {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.pipes[name]
}

// ListPipes возвращает список всех труб
func (m *Manager) ListPipes() []*models.Pipe {
	m.mu.RLock()
	defer m.mu.RUnlock()

	pipes := make([]*models.Pipe, 0, len(m.pipes))
	for _, pipe := range m.pipes {
		pipes = append(pipes, pipe)
	}
	return pipes
}

// startPipeServer запускает HTTP сервер для трубы
func (m *Manager) startPipeServer(pipe *models.Pipe) error {
	srv := server.NewPipeServer(pipe)
	m.servers[pipe.Name] = srv

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Ошибка сервера трубы %s: %v\n", pipe.Name, err)
		}
	}()

	return nil
}

// savePipes сохраняет трубы в JSON файл
func (m *Manager) savePipes() {
	data, err := json.MarshalIndent(m.pipes, "", "  ")
	if err != nil {
		fmt.Printf("Ошибка сериализации: %v\n", err)
		return
	}

	err = os.WriteFile(m.dataFile, data, 0644)
	if err != nil {
		fmt.Printf("Ошибка сохранения: %v\n", err)
	}
}

// loadPipes загружает трубы из JSON файла
func (m *Manager) loadPipes() {
	data, err := os.ReadFile(m.dataFile)
	if err != nil {
		return // Файла нет - это нормально при первом запуске
	}

	err = json.Unmarshal(data, &m.pipes)
	if err != nil {
		fmt.Printf("Ошибка загрузки труб: %v\n", err)
		return
	}

	// Перезапускаем серверы для загруженных труб
	for _, pipe := range m.pipes {
		m.startPipeServer(pipe)
	}
}

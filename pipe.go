// Package pipe предоставляет систему труб для передачи файлов через HTTP
package pipe

import (
	"github.com/kylek11cplus-bit/pipe-system/internal/client"
	"github.com/kylek11cplus-bit/pipe-system/internal/manager" 
	"github.com/kylek11cplus-bit/pipe-system/internal/models"
)

// Экспортируем основные типы для внешнего использования
type Manager = manager.Manager
type Pipe = models.Pipe
type File = models.File
type Client = client.Client

// Экспортируем структуры клиента
type FileInfo = client.FileInfo
type PipeInfo = client.PipeInfo

// NewManager создает новый менеджер труб
func NewManager(serverIP string) *Manager {
	return manager.NewManager(serverIP)
}

// NewClient создает новый клиент для подключения к трубе
func NewClient(serverIP string, port int, token string) *Client {
	return client.NewClient(serverIP, port, token)
}

// NewPipe создает новую трубу (обертка для удобства)
func NewPipe(name string, port int, serverIP string) *Pipe {
	return models.NewPipe(name, port, serverIP)
}

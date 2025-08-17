package models

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

// Pipe представляет трубу для передачи файлов
type Pipe struct {
	Name      string    `json:"name"`
	Port      int       `json:"port"`
	Token     string    `json:"token"`
	Files     []File    `json:"files"`
	CreatedAt time.Time `json:"created_at"`
	ServerIP  string    `json:"server_ip"`
}

// File представляет файл в трубе
type File struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Size     int64  `json:"size"`
	AddedAt  time.Time `json:"added_at"`
}

// NewPipe создает новую трубу с автоматически сгенерированным токеном
func NewPipe(name string, port int, serverIP string) *Pipe {
	return &Pipe{
		Name:      name,
		Port:      port,
		Token:     generateToken(),
		Files:     make([]File, 0),
		CreatedAt: time.Now(),
		ServerIP:  serverIP,
	}
}

// generateToken генерирует случайный токен доступа
func generateToken() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// AddFile добавляет файл в трубу
func (p *Pipe) AddFile(name, path string, size int64) {
	file := File{
		Name:    name,
		Path:    path,
		Size:    size,
		AddedAt: time.Now(),
	}
	p.Files = append(p.Files, file)
}

// RemoveFile удаляет файл из трубы
func (p *Pipe) RemoveFile(name string) bool {
	for i, file := range p.Files {
		if file.Name == name {
			p.Files = append(p.Files[:i], p.Files[i+1:]...)
			return true
		}
	}
	return false
}

// GetFile возвращает файл по имени
func (p *Pipe) GetFile(name string) *File {
	for _, file := range p.Files {
		if file.Name == name {
			return &file
		}
	}
	return nil
}

// TotalSize возвращает общий размер всех файлов в трубе
func (p *Pipe) TotalSize() int64 {
	var total int64
	for _, file := range p.Files {
		total += file.Size
	}
	return total
}

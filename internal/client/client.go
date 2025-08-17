package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// Client представляет клиент для подключения к трубам
type Client struct {
	serverIP string
	port     int
	token    string
	httpClient *http.Client
}

// FileInfo содержит информацию о файле на сервере
type FileInfo struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// PipeInfo содержит информацию о трубе
type PipeInfo struct {
	PipeName   string     `json:"pipe_name"`
	TotalFiles int        `json:"total_files"`
	TotalSize  int64      `json:"total_size"`
	Files      []FileInfo `json:"files"`
}

// NewClient создает новый клиент
func NewClient(serverIP string, port int, token string) *Client {
	// Максимально оптимизированный HTTP клиент
	transport := &http.Transport{
		// Максимальные пулы соединений
		MaxIdleConns:        200,
		MaxIdleConnsPerHost: 200,
		MaxConnsPerHost:     200,
		IdleConnTimeout:     120 * time.Second,
		
		// Отключаем сжатие для скорости
		DisableCompression: true,
		
		// Оптимизация TCP
		WriteBufferSize: 64 * 1024,  // 64KB write buffer
		ReadBufferSize:  64 * 1024,  // 64KB read buffer
		
		// Быстрые таймауты
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		
		// Keep-alive для повторных запросов
		DisableKeepAlives: false,
	}
	
	return &Client{
		serverIP: serverIP,
		port:     port,
		token:    token,
		httpClient: &http.Client{
			Transport: transport,
			Timeout:   0, // Без общего таймаута
		},
	}
}

// GetFiles получает список файлов в трубе
func (c *Client) GetFiles() (*PipeInfo, error) {
	baseURL := fmt.Sprintf("http://%s:%d/files", c.serverIP, c.port)
	
	// Добавляем токен в параметры запроса
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("ошибка парсинга URL: %v", err)
	}
	
	params := url.Values{}
	params.Add("token", c.token)
	u.RawQuery = params.Encode()

	resp, err := c.httpClient.Get(u.String())
	if err != nil {
		return nil, fmt.Errorf("ошибка подключения: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ошибка сервера (%d): %s", resp.StatusCode, string(body))
	}

	var pipeInfo PipeInfo
	err = json.NewDecoder(resp.Body).Decode(&pipeInfo)
	if err != nil {
		return nil, fmt.Errorf("ошибка парсинга ответа: %v", err)
	}

	return &pipeInfo, nil
}

// DownloadFile скачивает файл с прогресс баром
func (c *Client) DownloadFile(fileName string, progressCallback func(downloaded, total int64)) error {
	baseURL := fmt.Sprintf("http://%s:%d/files/%s", c.serverIP, c.port, url.PathEscape(fileName))
	
	// Добавляем токен в параметры запроса
	u, err := url.Parse(baseURL)
	if err != nil {
		return fmt.Errorf("ошибка парсинга URL: %v", err)
	}
	
	params := url.Values{}
	params.Add("token", c.token)
	u.RawQuery = params.Encode()

	resp, err := c.httpClient.Get(u.String())
	if err != nil {
		return fmt.Errorf("ошибка подключения: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("ошибка сервера (%d): %s", resp.StatusCode, string(body))
	}

	// Создаем папку downloads если её нет
	downloadsDir := "downloads"
	err = os.MkdirAll(downloadsDir, 0755)
	if err != nil {
		return fmt.Errorf("ошибка создания папки downloads: %v", err)
	}

	// Создаем локальный файл
	localPath := filepath.Join(downloadsDir, fileName)
	file, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("ошибка создания файла: %v", err)
	}
	defer file.Close()

	// Получаем размер файла из заголовков
	contentLength := resp.ContentLength
	
	// Создаем wrapper для отслеживания прогресса
	var downloaded int64
	reader := &progressReader{
		Reader: resp.Body,
		callback: func(n int64) {
			downloaded += n
			if progressCallback != nil {
				progressCallback(downloaded, contentLength)
			}
		},
	}

	// Оптимизация для больших файлов - используем 4MB буфер
	bufferSize := 4 * 1024 * 1024 // 4MB для максимальной скорости
	if contentLength > 0 && contentLength < 100*1024*1024 { // Для маленьких файлов (<100MB)
		bufferSize = 1024 * 1024 // 1MB
	}
	buf := make([]byte, bufferSize)
	_, err = io.CopyBuffer(file, reader, buf)
	if err != nil {
		os.Remove(localPath) // Удаляем неполный файл при ошибке
		return fmt.Errorf("ошибка скачивания файла: %v", err)
	}

	return nil
}

// progressReader оборачивает Reader для отслеживания прогресса
type progressReader struct {
	Reader   io.Reader
	callback func(int64)
}

func (pr *progressReader) Read(p []byte) (int, error) {
	n, err := pr.Reader.Read(p)
	if n > 0 && pr.callback != nil {
		pr.callback(int64(n))
	}
	return n, err
}

// TestConnection проверяет подключение к серверу
func (c *Client) TestConnection() error {
	_, err := c.GetFiles()
	return err
}

// Reconnect переподключается к новой трубе
func (c *Client) Reconnect(serverIP string, port int, token string) {
	c.serverIP = serverIP
	c.port = port
	c.token = token
}

// GetConnectionInfo возвращает информацию о текущем подключении
func (c *Client) GetConnectionInfo() (string, int, string) {
	return c.serverIP, c.port, c.token
}

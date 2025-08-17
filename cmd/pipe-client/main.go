package main

import (
	"bufio"
	"fmt"
	"os"
	"github.com/kylek11cplus-bit/pipe-system/internal/client"
	"strconv"
	"strings"
	"time"
)

func main() {
	fmt.Println("=== Pipe Client ===")
	fmt.Println("Клиент для скачивания файлов из труб")
	fmt.Println()

	// Получаем параметры подключения
	serverIP, port, token := getConnectionParams()
	
	// Создаем клиент
	c := client.NewClient(serverIP, port, token)
	
	// Тестируем подключение
	fmt.Printf("Подключение к %s:%d...\n", serverIP, port)
	err := c.TestConnection()
	if err != nil {
		fmt.Printf("Ошибка подключения: %v\n", err)
		fmt.Println("Проверьте IP, порт и токен")
		os.Exit(1)
	}

	fmt.Println("Подключено успешно!")
	fmt.Println()

	// Интерактивный режим
	runInteractiveMode(c)
}

// getConnectionParams получает параметры подключения от пользователя
func getConnectionParams() (string, int, string) {
	scanner := bufio.NewScanner(os.Stdin)

	// IP сервера
	fmt.Print("Введите IP сервера: ")
	scanner.Scan()
	serverIP := strings.TrimSpace(scanner.Text())
	if serverIP == "" {
		fmt.Println("IP сервера не может быть пустым")
		os.Exit(1)
	}

	// Порт
	fmt.Print("Введите порт: ")
	scanner.Scan()
	portStr := strings.TrimSpace(scanner.Text())
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		fmt.Println("Неверный порт")
		os.Exit(1)
	}

	// Токен
	fmt.Print("Введите токен доступа: ")
	scanner.Scan()
	token := strings.TrimSpace(scanner.Text())
	if token == "" {
		fmt.Println("Токен не может быть пустым")
		os.Exit(1)
	}

	return serverIP, port, token
}

// runInteractiveMode запускает интерактивный режим
func runInteractiveMode(c *client.Client) {
	scanner := bufio.NewScanner(os.Stdin)
	
	// Получаем начальную информацию о файлах
	pipeInfo, err := c.GetFiles()
	if err != nil {
		fmt.Printf("Ошибка получения списка файлов: %v\n", err)
		return
	}

	fmt.Printf("Подключено к трубе: %s\n", pipeInfo.PipeName)
	fmt.Printf("Доступно файлов: %d (общий размер: %s)\n", 
		pipeInfo.TotalFiles, formatSize(pipeInfo.TotalSize))
	fmt.Println()

	fmt.Println("Команды:")
	fmt.Println("  l, list              - показать файлы")
	fmt.Println("  d <номер>            - скачать файл по номеру")
	fmt.Println("  d <имя>              - скачать файл по имени")
	fmt.Println("  all                  - скачать все файлы")
	fmt.Println("  refresh              - обновить список файлов")
	fmt.Println("  c <ip> <port> <token> - переподключиться к другой трубе")
	fmt.Println("  q, quit              - выход")
	fmt.Println()

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}

		command := strings.TrimSpace(scanner.Text())
		if command == "" {
			continue
		}

		parts := strings.Fields(command)
		if len(parts) == 0 {
			continue
		}

		switch parts[0] {
		case "l", "list":
			handleList(pipeInfo)
		case "d", "download":
			handleDownload(c, pipeInfo, parts)
		case "all":
			handleDownloadAll(c, pipeInfo)
		case "refresh":
			pipeInfo = handleRefresh(c)
		case "c", "connect":
			pipeInfo = handleReconnect(c, parts)
		case "q", "quit", "exit":
			fmt.Println("До свидания!")
			return
		default:
			fmt.Printf("Неизвестная команда: %s\n", parts[0])
			fmt.Println("Введите 'help' или 'q' для выхода")
		}
		fmt.Println()
	}
}

// handleList показывает список файлов
func handleList(pipeInfo *client.PipeInfo) {
	if len(pipeInfo.Files) == 0 {
		fmt.Println("В трубе нет файлов")
		return
	}

	fmt.Printf("Файлы в трубе '%s':\n", pipeInfo.PipeName)
	for i, file := range pipeInfo.Files {
		fmt.Printf("%2d. %-30s (%s)\n", i+1, file.Name, formatSize(file.Size))
	}
	fmt.Printf("\nВсего: %d файлов (%s)\n", 
		pipeInfo.TotalFiles, formatSize(pipeInfo.TotalSize))
}

// handleDownload обрабатывает скачивание одного файла
func handleDownload(c *client.Client, pipeInfo *client.PipeInfo, parts []string) {
	if len(parts) != 2 {
		fmt.Println("Использование: d <номер_файла> или d <имя_файла>")
		return
	}

	var fileName string
	
	// Пробуем интерпретировать как номер
	if fileNum, err := strconv.Atoi(parts[1]); err == nil {
		if fileNum < 1 || fileNum > len(pipeInfo.Files) {
			fmt.Printf("Неверный номер файла. Доступно: 1-%d\n", len(pipeInfo.Files))
			return
		}
		fileName = pipeInfo.Files[fileNum-1].Name
	} else {
		// Интерпретируем как имя файла
		fileName = parts[1]
		found := false
		for _, file := range pipeInfo.Files {
			if file.Name == fileName {
				found = true
				break
			}
		}
		if !found {
			fmt.Printf("Файл '%s' не найден\n", fileName)
			return
		}
	}

	// Скачиваем файл с прогресс баром и ETA
	fmt.Printf("Скачивание %s...\n", fileName)
	startTime := time.Now()
	lastUpdate := time.Now()
	
	err := c.DownloadFile(fileName, func(downloaded, total int64) {
		if total > 0 {
			now := time.Now()
			// Обновляем прогресс каждые 0.5 секунд для плавности
			if now.Sub(lastUpdate) < 500*time.Millisecond && downloaded < total {
				return
			}
			lastUpdate = now
			
			progress := float64(downloaded) / float64(total) * 100
			elapsed := time.Since(startTime)
			
			// Простой прогресс бар
			barWidth := 30
			filled := int(float64(barWidth) * progress / 100)
			bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
			
			speed := float64(downloaded) / elapsed.Seconds() / 1024 / 1024 // MB/s
			
			// Расчет ETA
			eta := "--:--"
			if speed > 0 && downloaded > 0 {
				remaining := total - downloaded
				remainingSeconds := float64(remaining) / (speed * 1024 * 1024)
				eta = formatDuration(time.Duration(remainingSeconds * float64(time.Second)))
			}
			
			fmt.Printf("\r[%s] %.1f%% (%s/%s) %.1f MB/s ETA: %s", 
				bar, progress, formatSize(downloaded), formatSize(total), speed, eta)
		}
	})

	if err != nil {
		fmt.Printf("\nОшибка скачивания: %v\n", err)
		return
	}

	fmt.Printf("\nФайл успешно скачан в папку downloads/\n")
}

// handleDownloadAll скачивает все файлы с общим ETA
func handleDownloadAll(c *client.Client, pipeInfo *client.PipeInfo) {
	if len(pipeInfo.Files) == 0 {
		fmt.Println("В трубе нет файлов для скачивания")
		return
	}

	fmt.Printf("Скачивание всех файлов (%d шт, %s):\n", 
		pipeInfo.TotalFiles, formatSize(pipeInfo.TotalSize))

	// Общая статистика для всех файлов
	globalStartTime := time.Now()
	var totalDownloaded int64
	var remainingFiles []client.FileInfo
	
	// Копируем список файлов
	for _, file := range pipeInfo.Files {
		remainingFiles = append(remainingFiles, file)
	}

	for i, file := range pipeInfo.Files {
		fmt.Printf("\n[%d/%d] %s (%s)\n", i+1, len(pipeInfo.Files), file.Name, formatSize(file.Size))
		
		// Убираем текущий файл из оставшихся
		if len(remainingFiles) > 0 {
			remainingFiles = remainingFiles[1:]
		}
		
		startTime := time.Now()
		lastUpdate := time.Now()
		
		err := c.DownloadFile(file.Name, func(downloaded, total int64) {
			if total > 0 {
				now := time.Now()
				// Обновляем каждые 0.5 секунд
				if now.Sub(lastUpdate) < 500*time.Millisecond && downloaded < total {
					return
				}
				lastUpdate = now
				
				progress := float64(downloaded) / float64(total) * 100
				elapsed := time.Since(startTime)
				
				// Простой прогресс бар
				barWidth := 25
				filled := int(float64(barWidth) * progress / 100)
				bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
				
				speed := float64(downloaded) / elapsed.Seconds() / 1024 / 1024 // MB/s
				
				// ETA для текущего файла
				fileEta := "--:--"
				if speed > 0 {
					remainingBytes := total - downloaded
					remainingSeconds := float64(remainingBytes) / (speed * 1024 * 1024)
					fileEta = formatDuration(time.Duration(remainingSeconds * float64(time.Second)))
				}
				
				// Общий ETA для всех оставшихся файлов
				totalEta := "--:--"
				if speed > 0 {
					// Текущий файл
					remainingCurrentFile := total - downloaded
					timeForCurrentFile := float64(remainingCurrentFile) / (speed * 1024 * 1024)
					
					// Оставшиеся файлы
					var remainingSize int64
					for _, rf := range remainingFiles {
						remainingSize += rf.Size
					}
					timeForRemainingFiles := float64(remainingSize) / (speed * 1024 * 1024)
					
					totalSeconds := timeForCurrentFile + timeForRemainingFiles
					totalEta = formatDuration(time.Duration(totalSeconds * float64(time.Second)))
				}
				
				fmt.Printf("\r[%s] %.1f%% %.1f MB/s | Файл: %s | Общее: %s", 
					bar, progress, speed, fileEta, totalEta)
			}
		})

		if err != nil {
			fmt.Printf("\nОшибка скачивания %s: %v\n", file.Name, err)
			continue
		}
		
		totalDownloaded += file.Size
		fmt.Printf(" ✓ Готово\n")
	}

	globalElapsed := time.Since(globalStartTime)
	fmt.Printf("\nВсе файлы скачаны в папку downloads/\n")
	fmt.Printf("Общее время: %s | Средняя скорость: %.1f MB/s\n", 
		formatDuration(globalElapsed), 
		float64(totalDownloaded)/globalElapsed.Seconds()/1024/1024)
}

// handleRefresh обновляет информацию о файлах
func handleRefresh(c *client.Client) *client.PipeInfo {
	fmt.Print("Обновление списка файлов...")
	pipeInfo, err := c.GetFiles()
	if err != nil {
		fmt.Printf("\nОшибка обновления: %v\n", err)
		return nil
	}
	
	fmt.Printf(" Готово!\n")
	fmt.Printf("Доступно файлов: %d (общий размер: %s)\n", 
		pipeInfo.TotalFiles, formatSize(pipeInfo.TotalSize))
	
	return pipeInfo
}

// handleReconnect переподключается к другой трубе
func handleReconnect(c *client.Client, parts []string) *client.PipeInfo {
	if len(parts) != 4 {
		fmt.Println("Использование: c <ip> <port> <token>")
		fmt.Println("Пример: c 212.162.152.2 8081 abc123def456")
		return nil
	}

	// Парсим параметры
	newIP := parts[1]
	newPortStr := parts[2]
	newToken := parts[3]

	newPort, err := strconv.Atoi(newPortStr)
	if err != nil || newPort < 1 || newPort > 65535 {
		fmt.Printf("Неверный порт: %s\n", newPortStr)
		return nil
	}

	// Показываем текущее подключение
	currIP, currPort, currToken := c.GetConnectionInfo()
	fmt.Printf("Текущее подключение: %s:%d\n", currIP, currPort)
	fmt.Printf("Переподключение к: %s:%d...\n", newIP, newPort)

	// Переподключаемся
	c.Reconnect(newIP, newPort, newToken)

	// Тестируем новое подключение
	err = c.TestConnection()
	if err != nil {
		fmt.Printf("Ошибка подключения к новой трубе: %v\n", err)
		fmt.Println("Восстанавливаем предыдущее подключение...")
		
		// Возвращаемся к старому подключению
		c.Reconnect(currIP, currPort, currToken)
		return nil
	}

	// Получаем информацию о новой трубе
	pipeInfo, err := c.GetFiles()
	if err != nil {
		fmt.Printf("Ошибка получения файлов: %v\n", err)
		return nil
	}

	fmt.Printf("Успешно переподключены к трубе: %s\n", pipeInfo.PipeName)
	fmt.Printf("Доступно файлов: %d (общий размер: %s)\n", 
		pipeInfo.TotalFiles, formatSize(pipeInfo.TotalSize))

	return pipeInfo
}

// formatDuration форматирует время в читаемом виде
func formatDuration(d time.Duration) string {
	if d < 0 {
		return "--:--"
	}
	
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60
	
	if hours > 0 {
		return fmt.Sprintf("%d:%02d:%02d", hours, minutes, seconds)
	} else if minutes > 0 {
		return fmt.Sprintf("%d:%02d", minutes, seconds)
	} else {
		return fmt.Sprintf("0:%02d", seconds)
	}
}

// formatSize форматирует размер файла в читаемом виде
func formatSize(size int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)

	switch {
	case size >= GB:
		return fmt.Sprintf("%.1fGB", float64(size)/GB)
	case size >= MB:
		return fmt.Sprintf("%.1fMB", float64(size)/MB)
	case size >= KB:
		return fmt.Sprintf("%.1fKB", float64(size)/KB)
	default:
		return fmt.Sprintf("%dB", size)
	}
}

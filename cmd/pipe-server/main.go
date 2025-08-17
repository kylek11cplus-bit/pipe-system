package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"github.com/kylek11cplus-bit/pipe-system/internal/manager"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("=== Pipe Server ===")
	fmt.Println("Система управления трубами для передачи файлов")
	fmt.Println()

	// Получаем IP сервера
	serverIP := getServerIP()
	fmt.Printf("IP сервера установлен: %s\n", serverIP)

	// Создаем менеджер труб
	mgr := manager.NewManager(serverIP)
	fmt.Println("Менеджер труб запущен")
	fmt.Println()

	// Интерактивный CLI
	scanner := bufio.NewScanner(os.Stdin)
	
	fmt.Println("Команды:")
	fmt.Println("  create <имя> <порт>  - создать трубу")
	fmt.Println("  add <имя> <файл>     - добавить файл в трубу")
	fmt.Println("  remove <имя> <файл>  - удалить файл из трубы")
	fmt.Println("  list                 - список труб")
	fmt.Println("  token <имя>          - показать токен трубы")
	fmt.Println("  quit                 - выход")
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
		case "create":
			handleCreate(mgr, parts, serverIP)
		case "add":
			handleAdd(mgr, parts)
		case "remove":
			handleRemove(mgr, parts)
		case "list":
			handleList(mgr)
		case "token":
			handleToken(mgr, parts)
		case "quit", "exit", "q":
			fmt.Println("До свидания!")
			return
		default:
			fmt.Printf("Неизвестная команда: %s\n", parts[0])
			fmt.Println("Введите 'quit' для выхода")
		}
		fmt.Println()
	}
}

// getServerIP получает IP сервера от пользователя или автоматически
func getServerIP() string {
	scanner := bufio.NewScanner(os.Stdin)
	
	fmt.Print("Введите IP сервера (или Enter для автоопределения): ")
	scanner.Scan()
	input := strings.TrimSpace(scanner.Text())
	
	if input == "" {
		// Автоопределение внешнего IP
		if ip := getOutboundIP(); ip != "" {
			return ip
		}
		return "127.0.0.1" // fallback
	}
	
	return input
}

// getOutboundIP определяет внешний IP адрес
func getOutboundIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return ""
	}
	defer conn.Close()
	
	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String()
}

// handleCreate обрабатывает создание новой трубы
func handleCreate(mgr *manager.Manager, parts []string, serverIP string) {
	if len(parts) != 3 {
		fmt.Println("Использование: create <имя> <порт>")
		return
	}

	name := parts[1]
	port, err := strconv.Atoi(parts[2])
	if err != nil {
		fmt.Printf("Неверный порт: %s\n", parts[2])
		return
	}

	if port < 1 || port > 65535 {
		fmt.Println("Порт должен быть в диапазоне 1-65535")
		return
	}

	pipe, err := mgr.CreatePipe(name, port)
	if err != nil {
		fmt.Printf("Ошибка создания трубы: %v\n", err)
		return
	}

	fmt.Printf("Труба создана: %s\n", name)
	fmt.Printf("Адрес: %s:%d\n", serverIP, port)
	fmt.Printf("Токен: %s\n", pipe.Token)
	fmt.Printf("Клиентская команда: pipe-client %s %d %s\n", serverIP, port, pipe.Token)
}

// handleAdd обрабатывает добавление файла в трубу
func handleAdd(mgr *manager.Manager, parts []string) {
	if len(parts) != 3 {
		fmt.Println("Использование: add <имя_трубы> <путь_к_файлу>")
		return
	}

	pipeName := parts[1]
	filePath := parts[2]

	err := mgr.AddFile(pipeName, filePath)
	if err != nil {
		fmt.Printf("Ошибка добавления файла: %v\n", err)
		return
	}

	fmt.Printf("Файл добавлен в трубу '%s': %s\n", pipeName, filePath)
}

// handleRemove обрабатывает удаление файла из трубы
func handleRemove(mgr *manager.Manager, parts []string) {
	if len(parts) != 3 {
		fmt.Println("Использование: remove <имя_трубы> <имя_файла>")
		return
	}

	pipeName := parts[1]
	fileName := parts[2]

	err := mgr.RemoveFile(pipeName, fileName)
	if err != nil {
		fmt.Printf("Ошибка удаления файла: %v\n", err)
		return
	}

	fmt.Printf("Файл удален из трубы '%s': %s\n", pipeName, fileName)
}

// handleList показывает список всех труб
func handleList(mgr *manager.Manager) {
	pipes := mgr.ListPipes()
	if len(pipes) == 0 {
		fmt.Println("Нет активных труб")
		return
	}

	fmt.Println("Активные трубы:")
	for _, pipe := range pipes {
		fmt.Printf("  %s - %s:%d (токен: %s) - %d файлов (%s)\n",
			pipe.Name,
			pipe.ServerIP,
			pipe.Port,
			pipe.Token,
			len(pipe.Files),
			formatSize(pipe.TotalSize()),
		)
	}
}

// handleToken показывает токен трубы
func handleToken(mgr *manager.Manager, parts []string) {
	if len(parts) != 2 {
		fmt.Println("Использование: token <имя_трубы>")
		return
	}

	pipeName := parts[1]
	pipe := mgr.GetPipe(pipeName)
	if pipe == nil {
		fmt.Printf("Труба '%s' не найдена\n", pipeName)
		return
	}

	fmt.Printf("Токен трубы '%s': %s\n", pipeName, pipe.Token)
	fmt.Printf("Клиентская команда: pipe-client %s %d %s\n", 
		pipe.ServerIP, pipe.Port, pipe.Token)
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

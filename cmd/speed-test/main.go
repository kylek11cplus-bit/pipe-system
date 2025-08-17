package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func main() {
	fmt.Println("=== Диагностика скорости сети ===")
	fmt.Println()

	// Тест 1: Скорость записи на диск
	fmt.Print("Тест записи на диск (100MB)... ")
	diskSpeed := testDiskWrite()
	fmt.Printf("%.1f MB/s\n", diskSpeed)

	// Тест 2: HTTP скорость (тестовый файл)
	fmt.Print("Тест HTTP скорости... ")
	httpSpeed := testHTTPSpeed()
	fmt.Printf("%.1f MB/s\n", httpSpeed)

	fmt.Println()
	fmt.Println("=== Рекомендации ===")
	
	if diskSpeed < 50 {
		fmt.Println("⚠️  Медленная запись на диск (<50 MB/s)")
		fmt.Println("   - Используйте SSD вместо HDD")
		fmt.Println("   - Проверьте свободное место")
	} else {
		fmt.Println("✅ Скорость диска нормальная")
	}

	if httpSpeed < 10 {
		fmt.Println("⚠️  Медленное интернет соединение (<10 MB/s)")
		fmt.Println("   - Проверьте пропускную способность канала")
		fmt.Println("   - Попробуйте другой DNS (8.8.8.8)")
	} else {
		fmt.Println("✅ Скорость сети нормальная")
	}

	fmt.Println()
	fmt.Println("Для 15GB файла при 2 MB/s потребуется ~2 часа")
	fmt.Printf("С вашей скоростью диска (%.1f MB/s) - файл может загружаться быстрее\n", diskSpeed)
}

// testDiskWrite тестирует скорость записи на диск
func testDiskWrite() float64 {
	const fileSize = 100 * 1024 * 1024 // 100MB
	const bufferSize = 1024 * 1024     // 1MB buffer
	
	data := make([]byte, bufferSize)
	// Заполняем буфер данными
	for i := range data {
		data[i] = byte(i % 256)
	}

	file, err := os.Create("speed_test_temp.dat")
	if err != nil {
		return 0
	}
	defer os.Remove("speed_test_temp.dat")
	defer file.Close()

	start := time.Now()
	written := int64(0)
	
	for written < fileSize {
		n, err := file.Write(data)
		if err != nil {
			break
		}
		written += int64(n)
	}
	
	file.Sync() // Принудительная запись на диск
	elapsed := time.Since(start)

	mbps := float64(written) / elapsed.Seconds() / 1024 / 1024
	return mbps
}

// testHTTPSpeed тестирует HTTP скорость
func testHTTPSpeed() float64 {
	// Используем публичный тестовый файл
	testURL := "http://speedtest.tele2.net/10MB.zip"
	
	client := &http.Client{
		Transport: &http.Transport{
			MaxIdleConns:        10,
			MaxIdleConnsPerHost: 10,
			DisableCompression:  true,
		},
		Timeout: 30 * time.Second,
	}

	start := time.Now()
	resp, err := client.Get(testURL)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()

	// Читаем данные, но не записываем на диск
	buffer := make([]byte, 64*1024)
	downloaded := int64(0)
	
	for {
		n, err := resp.Body.Read(buffer)
		downloaded += int64(n)
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0
		}
	}

	elapsed := time.Since(start)
	mbps := float64(downloaded) / elapsed.Seconds() / 1024 / 1024
	return mbps
}

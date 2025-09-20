package metrics

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
)

// Метрики для системных ресурсов
var (
	cpuUsage = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "host_cpu_usage_percent",
			Help: "Текущее CPU значение в процентах.",
		},
		[]string{"core"},
	)

	memoryUsage = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "host_memory_usage_bytes",
			Help: "Текущее memory значение в байтах.",
		},
		[]string{"type"},
	)

	diskUsage = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "host_disk_usage_percent",
			Help: "Процентное использование disk для монтированных файлов.",
		},
		[]string{"mountpoint", "device"},
	)
)

// UpdateSystemMetrics собирает и обновляет метрики системных ресурсов
func UpdateSystemMetrics() {
	// Обновляем метрики каждые 5 секунд
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			updateCPUUsage()
			updateMemoryUsage()
			updateDiskUsage()
		}
	}
}

// updateCPUUsage обновляет метрики использования CPU
func updateCPUUsage() {
	percentages, err := cpu.Percent(0, true)
	if err != nil {
		log.Printf("Ошибка получения используемого CPU: %v", err)
		return
	}

	for i, percent := range percentages {
		cpuUsage.WithLabelValues(fmt.Sprintf("cpu%d", i)).Set(percent)
	}
}

// updateMemoryUsage обновляет метрики использования памяти
func updateMemoryUsage() {
	memory, err := mem.VirtualMemory()
	if err != nil {
		log.Printf("Ошибка получения используемого memory: %v", err)
		return
	}

	memoryUsage.WithLabelValues("used").Set(float64(memory.Used))
	memoryUsage.WithLabelValues("total").Set(float64(memory.Total))
	memoryUsage.WithLabelValues("available").Set(float64(memory.Available))
	memoryUsage.WithLabelValues("used_percent").Set(memory.UsedPercent)
}

// updateDiskUsage обновляет метрики использования диска
func updateDiskUsage() {
	partitions, err := disk.Partitions(false)
	if err != nil {
		log.Printf("Ошибка получения используемого disk partitions: %v", err)
		return
	}

	for _, partition := range partitions {
		// Пропускаем специальные файловые системы
		if strings.HasPrefix(partition.Device, "/dev/loop") ||
			strings.HasPrefix(partition.Mountpoint, "/boot/efi") ||
			strings.HasPrefix(partition.Mountpoint, "/snap") {
			continue
		}

		usage, err := disk.Usage(partition.Mountpoint)
		if err != nil {
			log.Printf("Ошибка получения используемого disk для %s: %v", partition.Mountpoint, err)
			continue
		}

		diskUsage.WithLabelValues(partition.Mountpoint, partition.Device).Set(usage.UsedPercent)
	}
}

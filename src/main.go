package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/bxrbasov/Kaspersky/lib/detection"
	"github.com/bxrbasov/Kaspersky/lib/metrics"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Создаем Gauge-метрику с одним лейблом 'host_type'.
var (
	hostTypeInfo = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "host_type_info",
			Help: "Информация о типе хоста, на котором запущен сервер (виртуальная машина, контейнер, физический сервер).",
		},
		[]string{"host_type"},
	)
)

func main() {
	// Определяем тип хоста при запуске приложения
	hostType := detection.DetectHostType()
	fmt.Printf("Значение типа хоста: %s\n", hostType)

	// Устанавливаем значение метрики типа хоста
	hostTypeInfo.WithLabelValues(hostType).Set(1)

	// Запускаем горутину для периодического обновления системных метрик
	go metrics.UpdateSystemMetrics()

	// Регистрируем обработчик для метрик Prometheus
	http.Handle("/metrics", promhttp.Handler())

	// Запускаем HTTP-сервер
	fmt.Println("Запускаем сервер на порту :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

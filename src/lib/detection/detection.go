package detection

import (
	"os"
	"strings"
)

// DetectHostType определяет тип хоста
func DetectHostType() string {
	// Проверка на контейнер
	if isContainer() {
		return "контейнер"
	}

	// Проверка на виртуальную машину
	if isVM() {
		return "виртуальная_машина"
	}

	return "физический_сервер"
}

func isContainer() bool {
	// Docker
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}

	// Kubernetes и другие контейнеры
	if cgroup, err := os.ReadFile("/proc/1/cgroup"); err == nil {
		content := string(cgroup)
		if strings.Contains(content, "docker") ||
			strings.Contains(content, "kubepods") ||
			strings.Contains(content, "containerd") {
			return true
		}
	}

	// Проверка через /proc/1/sched
	if sched, err := os.ReadFile("/proc/1/sched"); err == nil {
		content := string(sched)
		if strings.Contains(content, "init") &&
			!strings.Contains(content, "initd") {
			return true
		}
	}

	return false
}

func isVM() bool {
	// Проверка DMI
	if productName, err := os.ReadFile("/sys/class/dmi/id/product_name"); err == nil {
		name := strings.ToLower(string(productName))
		vmIndicators := []string{
			"vmware", "virtualbox", "kvm", "qemu", "xen",
			"parallels", "hyperv", "aws", "gcp", "azure",
		}
		for _, indicator := range vmIndicators {
			if strings.Contains(name, indicator) {
				return true
			}
		}
	}

	// Проверка через /proc/cpuinfo
	if cpuInfo, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		content := strings.ToLower(string(cpuInfo))
		if strings.Contains(content, "hypervisor") {
			return true
		}
	}

	// Проверка виртуальных устройств
	if _, err := os.Stat("/sys/bus/virtio/devices"); err == nil {
		return true
	}

	return false
}

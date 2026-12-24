package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Machine is the Umbrel itself. A container sees the whole machine's numbers in /proc and /sys.
type Machine struct {
	folder      string // On the drive to measure
	mutex       sync.Mutex
	at          time.Time
	idle, total uint64
	last        MachineState
}

type MachineState struct {
	CPU         float64 `json:"cpu"`
	Temperature float64 `json:"temperature"` // 0 if unknown
	MemoryUsed  uint64  `json:"memoryUsed"`
	MemoryTotal uint64  `json:"memoryTotal"`
	DiskUsed    uint64  `json:"diskUsed"`
	DiskTotal   uint64  `json:"diskTotal"`
	Uptime      int64   `json:"uptime"`
}

func (m *Machine) State() MachineState {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	if time.Since(m.at) < 2*time.Second {
		return m.last
	}
	m.at = time.Now()
	s := &m.last
	if content, err := os.ReadFile("/proc/stat"); err == nil {
		idle, total := parseCPU(string(content))
		if m.total != 0 && total > m.total {
			s.CPU = 100 * (1 - float64(idle-m.idle)/float64(total-m.total))
		}
		m.idle, m.total = idle, total
	}
	if content, err := os.ReadFile("/proc/meminfo"); err == nil {
		values := map[string]uint64{}
		for _, line := range strings.Split(string(content), "\n") {
			if parts := strings.Fields(line); len(parts) > 1 {
				values[parts[0]], _ = strconv.ParseUint(parts[1], 10, 64)
			}
		}
		s.MemoryTotal = values["MemTotal:"] << 10
		s.MemoryUsed = s.MemoryTotal - values["MemAvailable:"]<<10
	}
	var disk syscall.Statfs_t
	if syscall.Statfs(m.folder, &disk) == nil {
		s.DiskTotal = disk.Blocks * uint64(disk.Bsize)
		s.DiskUsed = s.DiskTotal - disk.Bavail*uint64(disk.Bsize)
	}
	if content, err := os.ReadFile("/proc/uptime"); err == nil {
		seconds, _, _ := strings.Cut(string(content), ".")
		s.Uptime, _ = strconv.ParseInt(seconds, 10, 64)
	}
	s.Temperature = temperature("/sys/class")
	return *s
}

func parseCPU(content string) (idle, total uint64) {
	line, _, _ := strings.Cut(content, "\n")
	for i, part := range strings.Fields(line) {
		if i == 0 || i > 8 { // The name, and guests that are counted already
			continue
		}
		value, _ := strconv.ParseUint(part, 10, 64)
		total += value
		if i == 4 || i == 5 {
			idle += value
		}
	}
	return idle, total
}

// temperature prefers the processor's own sensor.
func temperature(root string) float64 {
	read := func(file string) float64 {
		content, _ := os.ReadFile(file)
		value, _ := strconv.ParseFloat(strings.TrimSpace(string(content)), 64)
		return value / 1000
	}
	names, _ := filepath.Glob(root + "/hwmon/hwmon*/name")
	for _, file := range names {
		content, _ := os.ReadFile(file)
		switch strings.TrimSpace(string(content)) {
		case "coretemp", "k10temp", "zenpower", "cpu_thermal":
			if value := read(filepath.Join(filepath.Dir(file), "temp1_input")); value > 0 {
				return value
			}
		}
	}
	return read(root + "/thermal/thermal_zone0/temp")
}

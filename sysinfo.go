package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type RAMInfo struct {
	Total     float64
	Used      float64
	Available float64
	Percent   float64
}

func GetRAMInf() (RAMInfo, error) {
	output, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return RAMInfo{}, err
	}

	var memTotal, memAvailable float64
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "MemTotal:":
			memTotal, _ = strconv.ParseFloat(fields[1], 64)
		case "MemAvailable:":
			memAvailable, _ = strconv.ParseFloat(fields[1], 64)
		}
	}

	if memTotal == 0 {
		return RAMInfo{}, fmt.Errorf("failed to read MemTotal")
	}

	const KBtoGB = 1024 * 1024
	totalGB := memTotal / KBtoGB
	availGB := memAvailable / KBtoGB
	usedGB := totalGB - availGB
	percent := (usedGB / totalGB) * 100

	return RAMInfo{
		Total:     totalGB,
		Used:      usedGB,
		Available: availGB,
		Percent:   percent,
	}, nil
}

func GetUptime() (time.Duration, error) {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0, err
	}

	var uptimeSeconds float64

	_, err = fmt.Sscan(string(data), &uptimeSeconds)
	if err != nil {
		return 0, err
	}

	uptime := time.Duration(uptimeSeconds * float64(time.Second))
	return uptime, nil
}

type DiskInfo struct {
	Device     string
	Mountpoint string
	Total      float64
	Used       float64
	Available  float64
}

// Collecting hard drive info
func GetDiskInf() ([]DiskInfo, error) {
	data, err := os.ReadFile("/proc/mounts")
	if err != nil {
		return nil, err
	}

	var disks []DiskInfo
	foundDevices := make(map[string]bool)

	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		device, mount := fields[0], fields[1]
		if !strings.HasPrefix(device, "/dev/") || strings.HasPrefix(device, "/dev/loop") {
			continue
		}
		if mount == "/boot" || mount == "/boot/efi" || foundDevices[device] {
			continue
		}

		var stat syscall.Statfs_t
		if err := syscall.Statfs(mount, &stat); err != nil || stat.Blocks == 0 {
			continue
		}

		total := float64(stat.Blocks) * float64(stat.Bsize) / (1024 * 1024 * 1024)
		if total < 1.0 {
			continue
		}
		free := float64(stat.Bavail) * float64(stat.Bsize) / (1024 * 1024 * 1024)

		foundDevices[device] = true
		disks = append(disks, DiskInfo{
			Device:     filepath.Base(device),
			Mountpoint: mount,
			Total:      total,
			Used:       total - free,
			Available:  free,
		})
	}
	return disks, nil
}
func readCPU() (uint64, uint64) {
	// Reading and calculating CPU usage
	output, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0, 0
	}
	var label string
	var user, nice, system, idle, iowait, irq, softirq, steal uint64

	_, err = fmt.Sscan(string(output),
		&label, &user, &nice, &system, &idle, &iowait, &irq, &softirq, &steal,
	)
	if err != nil {
		return 0, 0
	}

	total := user + nice + system + idle + iowait + irq + softirq + steal
	idleVal := idle + iowait
	return idleVal, total
}

// Reads the CPU temperature in degrees Celsius
func readCPUTemp() float32 {
	//Check standard desktop/laptop hwmon CPU drivers
	hwmons, _ := filepath.Glob("/sys/class/hwmon/hwmon*")
	for _, dir := range hwmons {
		nameBytes, err := os.ReadFile(dir + "/name")
		if err != nil {
			continue
		}
		name := strings.TrimSpace(string(nameBytes))
		if name == "coretemp" || name == "k10temp" || name == "zenpower" {
			//Checking different processors models
			tempData, err := os.ReadFile(dir + "/temp1_input")
			if err == nil {
				var temp int
				if _, err := fmt.Sscan(strings.TrimSpace(string(tempData)), &temp); err == nil && temp > 0 {
					return float32(temp) / 1000.0
				}
			}
		}
	}

	//Fallback to ACPI thermal_zone* (common on laptops)
	zones, _ := filepath.Glob("/sys/class/thermal/thermal_zone*")
	for _, zone := range zones {
		typeBytes, err := os.ReadFile(zone + "/type")
		if err != nil {
			continue
		}
		zoneType := strings.TrimSpace(string(typeBytes))
		if zoneType == "x86_pkg_temp" || zoneType == "acpitz" {
			tempData, err := os.ReadFile(zone + "/temp")
			if err == nil {
				var temp int
				if _, err := fmt.Sscan(strings.TrimSpace(string(tempData)), &temp); err == nil && temp > 0 {
					return float32(temp) / 1000.0
				}
			}
		}
	}

	return 0
}

type CPUInfo struct {
	CPUPercent float32
	CPUTemp    float32
}

func GetCPUInf() CPUInfo {
	// Reading CPU usage
	idle1, total1 := readCPU()
	time.Sleep(100 * time.Millisecond)
	idle2, total2 := readCPU()

	if total2 <= total1 {
		return CPUInfo{}
	}

	totalDelta := float32(total2 - total1)
	idleDelta := float32(idle2 - idle1)

	cpuPercent := ((totalDelta - idleDelta) / totalDelta) * 100

	return CPUInfo{CPUPercent: cpuPercent, CPUTemp: readCPUTemp()}
}

type GPUInfo struct {
	Name     string
	Usage    float64
	Temp     float64
	MemUsed  float64
	MemTotal float64
}
type GPUDevice struct {
	VendorID   string
	CardPath   string // e.g. "/sys/class/drm/card1"
	DevicePath string // e.g. "/sys/class/drm/card1/device"
}

// Finding available GPU devices
func getGPUDevices() []GPUDevice {
	var devices []GPUDevice
	for i := 0; i <= 9; i++ {
		cardPath := fmt.Sprintf("/sys/class/drm/card%d", i)
		devicePath := cardPath + "/device"
		vendorFile := devicePath + "/vendor"
		data, err := os.ReadFile(vendorFile)
		if err != nil {
			continue
		}
		vendorID := strings.TrimSpace(string(data))
		devices = append(devices, GPUDevice{
			VendorID:   vendorID,
			CardPath:   cardPath,
			DevicePath: devicePath,
		})
	}
	return devices
}

// Collecting GPU Info
func GetGPUInf() ([]GPUInfo, error) {
	devices := getGPUDevices()
	var gpus []GPUInfo
	nvidiaIdx := 0

	for _, dev := range devices {
		var info GPUInfo
		var err error

		//Laptops and some PCs have multiple GPUs
		switch dev.VendorID {
		case "0x10de": // NVIDIA
			info, err = readNvidiaGPU(nvidiaIdx)
			nvidiaIdx++

		case "0x1002": // AMD and AMD integrated
			info, err = readAMDGPU(dev.DevicePath)

		case "0x8086": // Intel integrated
			info, err = readIntelGPU(dev.CardPath)

		default:
			continue
		}

		if err == nil {
			gpus = append(gpus, info)
		}
	}

	return gpus, nil
}

// NVIDIA: Uses nvidia-smi CLI
func readNvidiaGPU(index int) (GPUInfo, error) {
	cmd := exec.Command("nvidia-smi",
		"--query-gpu=name,utilization.gpu,temperature.gpu,memory.used,memory.total",
		"--format=csv,noheader,nounits",
	)
	out, err := cmd.Output()
	if err != nil {
		return GPUInfo{}, err
	}
	// Output format: "NVIDIA GeForce RTX 3060, 15, 48, 1200, 12288" (one line per GPU)
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if index < 0 || index >= len(lines) {
		return GPUInfo{}, fmt.Errorf("unexpected nvidia-smi format")
	}
	parts := strings.Split(strings.TrimSpace(lines[index]), ",")
	if len(parts) != 5 {
		return GPUInfo{}, fmt.Errorf("unexpected nvidia-smi format")
	}
	usage, _ := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	temp, _ := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
	memUsed, _ := strconv.ParseFloat(strings.TrimSpace(parts[3]), 64)
	memTotal, _ := strconv.ParseFloat(strings.TrimSpace(parts[4]), 64)
	return GPUInfo{
		Name:     strings.TrimSpace(parts[0]),
		Usage:    usage,
		Temp:     temp,
		MemUsed:  memUsed,
		MemTotal: memTotal,
	}, nil
}

func readAMDGPU(devicePath string) (GPUInfo, error) {
	readVal := func(filename string) float64 {
		data, err := os.ReadFile(devicePath + "/" + filename)
		if err != nil {
			return 0
		}
		val, _ := strconv.ParseFloat(strings.TrimSpace(string(data)), 64)
		return val
	}
	usage := readVal("gpu_busy_percent")
	// sysfs VRAM counters are in bytes
	memUsed := readVal("mem_info_vram_used") / (1024 * 1024)
	memTotal := readVal("mem_info_vram_total") / (1024 * 1024)

	var temp float64
	if matches, err := filepath.Glob(devicePath + "/hwmon/hwmon*/temp1_input"); err == nil && len(matches) > 0 {
		if data, err := os.ReadFile(matches[0]); err == nil {
			if val, err := strconv.ParseFloat(strings.TrimSpace(string(data)), 64); err == nil {
				temp = val / 1000.0
			}
		}
	}

	return GPUInfo{
		Name:     "AMD Radeon Graphics",
		Usage:    usage,
		Temp:     temp,
		MemUsed:  memUsed,
		MemTotal: memTotal,
	}, nil
}
func readIntelGPU(cardPath string) (GPUInfo, error) {
	// 1. Get current & max GPU frequency
	readFreq := func(file string) float64 {
		data, err := os.ReadFile(cardPath + "/" + file)
		if err != nil {
			return 0
		}
		var val float64
		fmt.Sscan(string(data), &val)
		return val
	}

	actFreq := readFreq("gt_act_freq_mhz")
	maxFreq := readFreq("gt_max_freq_mhz")

	var usage float64
	if maxFreq > 0 {
		usage = (actFreq / maxFreq) * 100
	}

	//Fetching the real model name via lspci
	name := "Intel Integrated Graphics"
	if out, err := exec.Command("lspci", "-d", "8086::0300").Output(); err == nil {
		lines := strings.Split(string(out), ": ")
		if len(lines) > 1 {
			name = strings.TrimSpace(lines[len(lines)-1])
		}
	}

	temp := readCPUTemp() // Same temperature as proc

	return GPUInfo{
		Name:     name,
		Usage:    usage,
		Temp:     float64(temp),
		MemUsed:  0, // Shares host system RAM
		MemTotal: 0,
	}, nil
}

type BatInfo struct {
	Capacity     int
	Status       string
	BatHealth    float64
	CyclesAmount int
	HasBattery   bool
}

// Collecting battery info
func GetBatInf() BatInfo {
	matches, err := filepath.Glob("/sys/class/power_supply/BAT*")
	if err != nil || len(matches) == 0 {
		return BatInfo{HasBattery: false}
	}
	batPath := matches[0]
	cap, err := os.ReadFile(batPath + "/capacity")
	if err != nil {
		return BatInfo{
			Capacity:     0,
			Status:       "",
			BatHealth:    0,
			CyclesAmount: 0,
			HasBattery:   false,
		}
	}
	capacity, err := strconv.Atoi(strings.TrimSpace(string(cap)))
	if err != nil {
		return BatInfo{
			Capacity:     0,
			Status:       "",
			BatHealth:    0,
			CyclesAmount: 0,
			HasBattery:   false,
		}
	}

	stat, err := os.ReadFile(batPath + "/status")
	if err != nil {
		return BatInfo{
			Capacity:     0,
			Status:       "",
			BatHealth:    0,
			CyclesAmount: 0,
			HasBattery:   false,
		}
	}

	status := strings.TrimSpace(string(stat))

	chf, err := os.ReadFile(batPath + "/charge_full")
	if err != nil {
		return BatInfo{
			Capacity:     0,
			Status:       "",
			BatHealth:    0,
			CyclesAmount: 0,
			HasBattery:   false,
		}
	}
	chargeFull, err := strconv.Atoi(strings.TrimSpace(string(chf)))
	if err != nil {
		return BatInfo{
			Capacity:     0,
			Status:       "",
			BatHealth:    0,
			CyclesAmount: 0,
			HasBattery:   false,
		}
	}

	chfd, err := os.ReadFile(batPath + "/charge_full_design")
	if err != nil {
		return BatInfo{
			Capacity:     0,
			Status:       "",
			BatHealth:    0,
			CyclesAmount: 0,
			HasBattery:   false,
		}
	}
	chargeFullDesign, err := strconv.Atoi(strings.TrimSpace(string(chfd)))
	if err != nil {
		return BatInfo{
			Capacity:     0,
			Status:       "",
			BatHealth:    0,
			CyclesAmount: 0,
			HasBattery:   false,
		}
	}

	batHealth := (float64(chargeFull) / float64(chargeFullDesign)) * 100

	cyclesAmount, err := os.ReadFile(batPath + "/cycle_count")
	if err != nil {
		return BatInfo{
			Capacity:     capacity,
			Status:       status,
			BatHealth:    batHealth,
			CyclesAmount: 0,
			HasBattery:   true,
		}
	}
	cyclesAm, err := strconv.Atoi(strings.TrimSpace(string(cyclesAmount)))
	if err != nil {
		return BatInfo{
			Capacity:     capacity,
			Status:       status,
			BatHealth:    batHealth,
			CyclesAmount: 0,
			HasBattery:   true,
		}
	}

	return BatInfo{
		Capacity:     capacity,
		Status:       status,
		BatHealth:    batHealth,
		CyclesAmount: cyclesAm,
		HasBattery:   true,
	}
}

// Colleting all system stats intp one struct
type Stats struct {
	CPU    CPUInfo
	RAM    RAMInfo
	Disk   []DiskInfo
	GPU    []GPUInfo
	Bat    BatInfo
	Uptime time.Duration
}

func CollectStats() Stats {
	var proc CPUInfo
	var ram RAMInfo
	var bat BatInfo
	var gpu []GPUInfo
	var disk []DiskInfo
	var uptime time.Duration

	proc = GetCPUInf()
	ram, err := GetRAMInf()
	if err != nil {
		return Stats{}
	}
	bat = GetBatInf()
	gpu, err = GetGPUInf()
	if err != nil {
		return Stats{}
	}
	disk, err = GetDiskInf()
	if err != nil {
		return Stats{}
	}
	uptime, err = GetUptime()
	if err != nil {
		return Stats{}
	}
	return Stats{
		CPU:    proc,
		RAM:    ram,
		Disk:   disk,
		GPU:    gpu,
		Bat:    bat,
		Uptime: uptime,
	}
}

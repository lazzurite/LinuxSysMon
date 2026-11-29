package main

import (
	"fmt"
)

func main() {
	ram, err := GetRAMInf()
	if err == nil {
		fmt.Printf("RAM: %.2f / %.2f GB (%.1f%% used) | Avail: %.2f GB\n", ram.Used, ram.Total, ram.Percent, ram.Available)
	}
	uptime, _ := GetUptime()
	fmt.Printf("Uptime: %v \n", uptime)
	disk, _ := GetDiskInf()
	fmt.Printf("Disk: %.2f , Busy: %.2f, Free: %.2f GB\n", disk[0], disk[1], disk[2])
	cpu, temp := GetCPUInf()
	fmt.Printf("CPU: %.2f%% used\nTemp: %.2f °C\n", cpu, temp)
	gpus, err := GetGPUInf()
	if err == nil {
		for _, gpu := range gpus {
			fmt.Printf("GPU: %s | VRAM: %.2f/%.2f GB used | Usage: %.2f%% | Temp: %.2f°C\n",
				gpu.Name, gpu.MemUsed/1024, gpu.MemTotal/1024, gpu.Usage, gpu.Temp)
		}
	}
	battery := GetBatInf()
	fmt.Printf("Battery: %d%% | Status: %s | Health: %.2f%% | Cycles: %d\n", battery.Capacity, battery.Status, battery.BatHealth, battery.CyclesAmount)
}

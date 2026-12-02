package main

import "fmt"

func main() {
	stats := CollectStats()

	fmt.Printf("CPU:     %.1f%% | Temp: %.1f°C\n", stats.CPU.CPUPercent, stats.CPU.CPUTemp)
	fmt.Printf("RAM:     %.2f / %.2f GB (Available: %.2f GB, %.1f%%)\n",
		stats.RAM.Used, stats.RAM.Total, stats.RAM.Available, stats.RAM.Percent)
	fmt.Printf("Disk:    %.2f / %.2f GB (Available: %.2f GB)\n",
		stats.Disk.Used, stats.Disk.Total, stats.Disk.Available)

	if len(stats.GPU) == 0 {
		fmt.Println("GPU:     None detected")
	} else {
		for i, gpu := range stats.GPU {
			if gpu.MemTotal > 0 {
				fmt.Printf("GPU %d:   %s | Usage: %.1f%% | Temp: %.1f°C | VRAM: %.0f / %.0f MB\n",
					i, gpu.Name, gpu.Usage, gpu.Temp, gpu.MemUsed, gpu.MemTotal)
			} else {
				fmt.Printf("GPU %d:   %s | Usage: %.1f%% | Temp: %.1f°C (Shared RAM)\n",
					i, gpu.Name, gpu.Usage, gpu.Temp)
			}
		}
	}

	if stats.Bat.HasBattery {
		fmt.Printf("Battery: %d%% (%s) | Health: %.1f%% | Cycles: %d\n",
			stats.Bat.Capacity, stats.Bat.Status, stats.Bat.BatHealth, stats.Bat.CyclesAmount)
	} else {
		fmt.Println("Battery: Not detected")
	}

	fmt.Printf("Uptime: %s\n", stats.Uptime)
}

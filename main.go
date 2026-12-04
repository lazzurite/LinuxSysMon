package main

import (
	"fmt"
	"image/color"
	"runtime/debug"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Defining coloring struct and implementing methods
type colorTheme struct {
	fyne.Theme
	fg      color.Color
	primary color.Color
}

// Overriding Color method for theme
func (t colorTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == theme.ColorNameForeground && t.fg != nil {
		return t.fg
	}
	if name == theme.ColorNamePrimary && t.primary != nil {
		return t.primary
	}
	return t.Theme.Color(name, variant)
}

// Funcs that color labels and progressbars
func themedLabel(c color.Color, l *widget.Label) fyne.CanvasObject {
	return container.NewThemeOverride(l, colorTheme{Theme: theme.DefaultTheme(), fg: c})
}

func themedBar(c color.Color, b *widget.ProgressBar) fyne.CanvasObject {
	return container.NewThemeOverride(b, colorTheme{Theme: theme.DefaultTheme(), primary: c})
}

func main() {
	ticker := time.NewTicker(1 * time.Second)

	//Building Fyne window
	a := app.New()
	w := a.NewWindow("Linux System Monitor by lazzurite")
	w.Resize(fyne.NewSize(1200, 800))
	statusLabel := widget.NewLabel("Starting the program...")
	CPULabel := widget.NewLabel("CPU:")
	CPUProgressBar := widget.NewProgressBar()
	RAMLabel := widget.NewLabel("RAM:")
	RAMProgressBar := widget.NewProgressBar()
	DiskLabel := widget.NewLabel("Disk:")
	DiskProgressBar := widget.NewProgressBar()
	BatLabel := widget.NewLabel("Battery:")
	BatProgressBar := widget.NewProgressBar()
	UptimeLabel := widget.NewLabel("Uptime:")
	gpuBox := container.NewVBox()
	var gpuLabels []*widget.Label
	var progressBars []*widget.ProgressBar
	cpuColor := color.NRGBA{R: 56, G: 189, B: 248, A: 255}  // Sky blue
	ramColor := color.NRGBA{R: 74, G: 222, B: 128, A: 255}  // Green
	diskColor := color.NRGBA{R: 251, G: 146, B: 60, A: 255} // Orange
	batColor := color.NRGBA{R: 250, G: 204, B: 21, A: 255}  // Yellow
	gpuColors := []color.Color{
		color.NRGBA{R: 244, G: 114, B: 182, A: 255}, // Pink
		color.NRGBA{R: 45, G: 212, B: 191, A: 255},  // Teal
		color.NRGBA{R: 248, G: 113, B: 113, A: 255}, // Coral
	}

	w.SetContent(container.NewVBox(
		statusLabel,
		themedLabel(cpuColor, CPULabel),
		themedBar(cpuColor, CPUProgressBar),
		gpuBox,
		themedLabel(ramColor, RAMLabel),
		themedBar(ramColor, RAMProgressBar),
		themedLabel(diskColor, DiskLabel),
		themedBar(diskColor, DiskProgressBar),
		themedLabel(batColor, BatLabel),
		themedBar(batColor, BatProgressBar),
		UptimeLabel,
	))

	//using Fyne anonimous func to update every second (Fyne.Do)
	go func() {
		//If something went wrong :)
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("Recovered:", r)
				statusLabel.SetText(string(debug.Stack()))
			}
		}()
		for range ticker.C {

			stats := CollectStats()
			fyne.Do(func() {
				statusLabel.SetText("Updating every second")

				CPULabel.SetText(fmt.Sprintf("CPU:     %.1f%% | Temp: %.1f°C", stats.CPU.CPUPercent, stats.CPU.CPUTemp))
				CPUProgressBar.SetValue(float64(stats.CPU.CPUPercent) / 100)

				if len(stats.GPU) == 0 {
					if len(progressBars) > 0 || len(gpuBox.Objects) == 0 {
						gpuLabels = nil
						progressBars = nil
						gpuBox.Objects = []fyne.CanvasObject{widget.NewLabel("GPU:     None detected")}
						gpuBox.Refresh()
					}
				}

				if len(progressBars) != len(stats.GPU) {
					gpuLabels = make([]*widget.Label, len(stats.GPU))
					progressBars = make([]*widget.ProgressBar, len(stats.GPU))
					gpuBox.RemoveAll()
					for i := range stats.GPU {
						gpuLabels[i] = widget.NewLabel("")
						progressBars[i] = widget.NewProgressBar()
						c := gpuColors[i%len(gpuColors)]
						gpuBox.Add(themedLabel(c, gpuLabels[i]))
						gpuBox.Add(themedBar(c, progressBars[i]))
					}
					gpuBox.Refresh()
				}

				for i, gpu := range stats.GPU {
					if gpu.MemTotal > 0 {
						gpuLabels[i].SetText(fmt.Sprintf("GPU %d:   %s | Usage: %.1f%% | Temp: %.1f°C | VRAM: %.0f / %.0f MB",
							i, gpu.Name, gpu.Usage, gpu.Temp, gpu.MemUsed, gpu.MemTotal))
					} else {
						gpuLabels[i].SetText(fmt.Sprintf("GPU %d:   %s | Usage: %.1f%% | Temp: %.1f°C (Shared RAM)",
							i, gpu.Name, gpu.Usage, gpu.Temp))
					}
					progressBars[i].SetValue(gpu.Usage / 100)
				}
				RAMLabel.SetText(fmt.Sprintf("RAM:     %.2f / %.2f GB (Available: %.2f GB, %.1f%%)",
					stats.RAM.Used, stats.RAM.Total, stats.RAM.Available, stats.RAM.Percent))
				RAMProgressBar.SetValue(stats.RAM.Percent / 100)

				DiskLabel.SetText(fmt.Sprintf("Disk:    %.2f / %.2f GB (Available: %.2f GB)",
					stats.Disk.Used, stats.Disk.Total, stats.Disk.Available))
				if stats.Disk.Total > 0 {
					DiskProgressBar.SetValue(stats.Disk.Used / stats.Disk.Total)
				} else {
					DiskProgressBar.SetValue(0)
				}

				if stats.Bat.HasBattery {
					BatLabel.SetText(fmt.Sprintf("Battery: %d%% (%s) | Health: %.1f%% | Cycles: %d",
						stats.Bat.Capacity, stats.Bat.Status, stats.Bat.BatHealth, stats.Bat.CyclesAmount))
					BatProgressBar.SetValue(float64(stats.Bat.Capacity) / 100)
				} else {
					BatLabel.SetText("Battery: Not detected")
					BatProgressBar.SetValue(0)
				}

				UptimeLabel.SetText(fmt.Sprintf("Uptime: %s", stats.Uptime.Truncate(time.Second)))

			})
		}

	}()

	w.ShowAndRun()
}

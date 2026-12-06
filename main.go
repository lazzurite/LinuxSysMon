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
	w.Resize(fyne.NewSize(1200, 700))
	statusLabel := widget.NewLabel("Starting the program...")
	CPULabel := widget.NewLabel("CPU:")
	CPUProgressBar := widget.NewProgressBar()
	RAMLabel := widget.NewLabel("RAM:")
	RAMProgressBar := widget.NewProgressBar()
	BatLabel := widget.NewLabel("Battery:")
	BatProgressBar := widget.NewProgressBar()
	UptimeLabel := widget.NewLabel("Uptime:")
	gpuBox := container.NewVBox()
	diskBox := container.NewVBox()
	var gpuLabels []*widget.Label
	var progressBars []*widget.ProgressBar
	var diskLabels []*widget.Label
	var diskProgressBars []*widget.ProgressBar
	cpuColor := color.NRGBA{R: 56, G: 189, B: 248, A: 255}  // Sky blue
	ramColor := color.NRGBA{R: 74, G: 222, B: 128, A: 255}  // Green
	diskColor := color.NRGBA{R: 251, G: 146, B: 60, A: 255} // Orange
	batColor := color.NRGBA{R: 250, G: 204, B: 21, A: 255}  // Yellow
	gpuColors := []color.Color{
		color.NRGBA{R: 244, G: 114, B: 182, A: 255}, // Pink
		color.NRGBA{R: 45, G: 212, B: 191, A: 255},  // Teal
		color.NRGBA{R: 248, G: 113, B: 113, A: 255}, // Coral
	}

	cpuCard := widget.NewCard("Processor", "", container.NewVBox(
		themedLabel(cpuColor, CPULabel),
		themedBar(cpuColor, CPUProgressBar),
	))
	gpuCard := widget.NewCard("Graphics Card", "", gpuBox)
	ramCard := widget.NewCard("Memory", "", container.NewVBox(
		themedLabel(ramColor, RAMLabel),
		themedBar(ramColor, RAMProgressBar),
	))
	diskCard := widget.NewCard("Disk", "", diskBox)
	batCard := widget.NewCard("Battery", "", container.NewVBox(
		themedLabel(batColor, BatLabel),
		themedBar(batColor, BatProgressBar),
	))
	uptimeCard := widget.NewCard("Uptime", "", UptimeLabel)

	//Correcting window size so it doesn't cover the whole monitor
	leftCol := container.NewVBox(cpuCard, ramCard, batCard)
	rightCol := container.NewVBox(gpuCard, diskCard, uptimeCard)
	grid := container.NewGridWithColumns(2, leftCol, rightCol)

	w.SetContent(container.NewBorder(
		statusLabel,
		nil, nil, nil,
		container.NewVScroll(grid),
	))

	//Using Fyne anonimous func to update every second (Fyne.Do)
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
						gpuLabels[i].Wrapping = fyne.TextWrapWord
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

				if len(stats.Disk) == 0 {
					diskLabels = nil
					diskProgressBars = nil
					diskBox.Objects = []fyne.CanvasObject{widget.NewLabel("Disks:     None detected")}
					diskBox.Refresh()
				}
				if len(diskProgressBars) != len(stats.Disk) {
					diskLabels = make([]*widget.Label, len(stats.Disk))
					diskProgressBars = make([]*widget.ProgressBar, len(stats.Disk))
					diskBox.RemoveAll()
					for i := range stats.Disk {
						diskLabels[i] = widget.NewLabel("")
						diskLabels[i].Wrapping = fyne.TextWrapWord
						diskProgressBars[i] = widget.NewProgressBar()
						c := diskColor
						diskBox.Add(themedLabel(c, diskLabels[i]))
						diskBox.Add(themedBar(c, diskProgressBars[i]))
					}
					diskBox.Refresh()
				}
				for i, disk := range stats.Disk {
					diskRatio := 0.0
					if disk.Total > 0 {
						diskRatio = disk.Used / disk.Total
					}
					diskLabels[i].SetText(fmt.Sprintf("Disk %d:   %s | %.1f%% Used | %.2f / %.2f GB",
						i, disk.Device, diskRatio*100, disk.Used, disk.Total))
					diskProgressBars[i].SetValue(diskRatio)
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

### LinuxSysMon

**LinuxSysMon** is a lightweight Linux system monitor built with Go and Fyne.

* Updates every second with color-coded labels and progress bars
* **CPU**: Usage percentage and temperature
* **GPUs**: Multi-GPU detection supporting NVIDIA, AMD, and Intel integrated graphics
* **RAM & Disk**: Used, available, and total space in GB
* **Battery**: Charge percentage, status, health, and cycle count (auto-detects battery)
* **Uptime**: Live system uptime
<img width="2560" height="1600" alt="Screenshot from 2026-12-04 18-39-58" src="https://github.com/user-attachments/assets/c8762b3c-2259-45f8-81d8-9dc6d91f7525" />


### Compatibility

This program should work on virtually any modern Linux distribution (Ubuntu, Debian, Linux Mint, Pop!_OS, Fedora, Arch, Manjaro, openSUSE, EndeavourOS, Gentoo, NixOS, Alpine, etc.).

### How to Download & Run

**Linux**: Download `LinuxSysMon` from the [Releases](../../releases) page, run with double click or run `chmod +x LinuxSysMon`, and launch it (`./LinuxSysMon`).

**Build from source**:
```bash
go build -o LinuxSysMon .
./LinuxSysMon
```

* Built using Go packages documentation from https://pkg.go.dev, Fyne guides from https://docs.fyne.io and some research help from Google AI

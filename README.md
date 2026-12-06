### LinuxSysMon

**LinuxSysMon** is a lightweight Linux system monitor built with Go and Fyne.

* Updates every second with color-coded labels and progress bars
* **CPU**: Usage percentage and temperature
* **GPUs**: Multi-GPU detection supporting NVIDIA, AMD, and Intel integrated graphics
* **RAM & Disks**: Used, available, and total space in GB
* **Battery**: Charge percentage, status, health, and cycle count (auto-detects battery)
* **Uptime**: Live system uptime
<img width="1280" height="803" alt="image" src="https://github.com/user-attachments/assets/7c0c080c-6878-48e3-a390-49edb2ce1a2a" />




### Compatibility

This program should work on virtually any modern Linux distribution (Ubuntu, Debian, Linux Mint, Pop!_OS, Fedora, Arch, Manjaro, openSUSE, EndeavourOS, Gentoo, NixOS, Alpine, etc.).

### How to Download & Run

**Linux**: Download `LinuxSysMon` from the [Releases](../../releases) page, run with double click or run `chmod +x LinuxSysMon`, and launch it (`~/Downloads/LinuxSysMon`).

**Build from source**:
```bash
go build -o LinuxSysMon .
./LinuxSysMon
```

* Built using Go packages documentation from https://pkg.go.dev, Fyne documentation from https://docs.fyne.io and some research help from Google AI

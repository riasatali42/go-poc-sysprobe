# sysprobe (POC)

Cross-platform Go CLI to inspect system/process info on Windows and macOS.

## Build

- Windows:
  - `go build -o sysprobe.exe ./cmd/sysprobe`
- macOS:
  - `go build -o sysprobe ./cmd/sysprobe`

Go 1.22+ required. Dependencies managed via Go modules.

## Usage

Each command prints JSON to stdout.

- List processes
  - Windows: `sysprobe.exe process list`
  - macOS: `./sysprobe process list`

- Kill a process (and children)
  - `sysprobe process kill --pid <PID>`

- Virtualization detection
  - `sysprobe virt detect`

- System information
  - `sysprobe sys info`

- Devices
  - USB: `sysprobe devices usb`
  - Bluetooth: `sysprobe devices bluetooth`
  - Displays: `sysprobe devices displays`

- Network adapters
  - `sysprobe network adapters`

## Notes

- Some fields may be empty depending on permissions and platform capabilities.
- Windows uses PowerShell CIM/WMI and PnP queries for several features.
- macOS uses `system_profiler`, `sysctl`, and `ioreg` as data sources.
- No external tools like `jq` are required at runtime.
- Elevation is generally not required; however, certain Bluetooth/registry details on Windows may be richer with admin rights.

## Roadmap

- Enrich network details (gateway/DNS/DHCP, Wi-Fi SSID) per platform.
- Add logging and verbose mode.
- Unit tests and CI.

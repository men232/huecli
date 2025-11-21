# Philips Hue BLE Controller

A command-line interface for controlling Philips Hue lights via Bluetooth Low Energy (BLE).

## Features

- Scan for nearby Philips Hue BLE devices
- Turn lights on/off
- Set brightness levels (0-100%)
- Control multiple devices simultaneously
- Parallel execution for faster multi-device operations

## Installation

```bash
go build -o huecli
```

## Usage

### Scan for Devices

```bash
huecli scan
```

### Turn Lights On

```bash
huecli on <device_addr> [device_addr...]
```

Example:

```bash
huecli on AA:BB:CC:DD:EE:FF
huecli on AA:BB:CC:DD:EE:FF 11:22:33:44:55:66
```

### Turn Lights Off

```bash
huecli off <device_addr> [device_addr...]
```

Example:

```bash
huecli off AA:BB:CC:DD:EE:FF
```

### Set Brightness

```bash
huecli brightness <level> <device_addr> [device_addr...]
```

Example:

```bash
huecli brightness 50 AA:BB:CC:DD:EE:FF
huecli brightness 75 AA:BB:CC:DD:EE:FF 11:22:33:44:55:66
```

## Pairing

On connection to a light this module will attempt to pair to the light if it is not already paired. To pair with a light it must be in pairing mode, this can be activated in the Philips Hue app.

**Settings → Voice Assistants → Amazon Alexa or Google Home → Make Discoverable**

## Platform Notes

- **macOS**: Device addresses will be UUIDs instead of MAC addresses
- **Linux/Raspberry Pi**: Device addresses will be standard MAC addresses (AA:BB:CC:DD:EE:FF format)

## Requirements

- Go 1.16 or higher
- Bluetooth adapter
- [TinyGo Bluetooth library](https://github.com/tinygo-org/bluetooth)

## Dependencies

```bash
go get tinygo.org/x/bluetooth
```

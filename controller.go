package main

import (
	"fmt"
	"strings"
	"time"

	"tinygo.org/x/bluetooth"
)

var (
	// Light Control Service
	hueServiceUUID = bluetooth.NewUUID([16]byte{
		0x93, 0x2c, 0x32, 0xbd, 0x00, 0x00, 0x47, 0xa2,
		0x83, 0x5a, 0xa8, 0xd4, 0x55, 0xb8, 0x59, 0xdd,
	})

	// Light ON/OFF Characteristic
	hueLightCharUUID = bluetooth.NewUUID([16]byte{
		0x93, 0x2c, 0x32, 0xbd, 0x00, 0x02, 0x47, 0xa2,
		0x83, 0x5a, 0xa8, 0xd4, 0x55, 0xb8, 0x59, 0xdd,
	})

	// Brightness Characteristic
	hueBrightnessCharUUID = bluetooth.NewUUID([16]byte{
		0x93, 0x2c, 0x32, 0xbd, 0x00, 0x03, 0x47, 0xa2,
		0x83, 0x5a, 0xa8, 0xd4, 0x55, 0xb8, 0x59, 0xdd,
	})
)

type HueController struct {
	adapter           *bluetooth.Adapter
	device            bluetooth.Device
	lightChar         bluetooth.DeviceCharacteristic
	brightnessChar    bluetooth.DeviceCharacteristic
	connected         bool
	discoveredDevices map[string]bluetooth.Address
}

func NewHueController(adapter *bluetooth.Adapter) *HueController {
	return &HueController{
		adapter:           adapter,
		discoveredDevices: make(map[string]bluetooth.Address),
	}
}

func (hc *HueController) ScanDevices(timeout time.Duration) error {
	fmt.Println("🔍 Scanning for Hue devices...")

	devices := make(map[string]bluetooth.ScanResult)
	done := make(chan struct{})

	go func() {
		time.Sleep(timeout)
		hc.adapter.StopScan()
		close(done)
	}()

	err := hc.adapter.Scan(func(adapter *bluetooth.Adapter, result bluetooth.ScanResult) {
		name := result.LocalName()
		if name == "" {
			return
		}

		// Only show Hue devices
		if strings.Contains(strings.ToLower(name), "hue") {
			addrStr := result.Address.String()
			devices[addrStr] = result
			hc.discoveredDevices[addrStr] = result.Address
			fmt.Printf("  %s\n    Name: %s\n    RSSI: %d\n\n",
				addrStr, name, result.RSSI)
		}
	})

	if err != nil {
		return fmt.Errorf("failed to start scan: %w", err)
	}

	<-done

	if len(devices) == 0 {
		fmt.Println("No Hue devices found")
	} else {
		fmt.Printf("Found %d device(s)\n", len(devices))
	}

	return nil
}

func (hc *HueController) ConnectByAddress(addressStr string) error {
	// Parse UUID directly from string (macOS uses UUIDs as addresses)
	uuid, err := bluetooth.ParseUUID(addressStr)
	if err != nil {
		return fmt.Errorf("invalid UUID format: %w", err)
	}

	addr := bluetooth.Address{UUID: uuid}

	// Connect
	device, err := hc.adapter.Connect(addr, bluetooth.ConnectionParams{})
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	hc.device = device
	hc.connected = true

	// Discover services
	services, err := device.DiscoverServices([]bluetooth.UUID{hueServiceUUID})
	if err != nil {
		return fmt.Errorf("failed to discover services: %w", err)
	}

	if len(services) == 0 {
		return fmt.Errorf("hue service not found")
	}

	// Discover characteristics
	chars, err := services[0].DiscoverCharacteristics([]bluetooth.UUID{
		hueLightCharUUID,
		hueBrightnessCharUUID,
	})
	if err != nil {
		return fmt.Errorf("failed to discover characteristics: %w", err)
	}

	// Find the right characteristics
	foundLight := false
	for _, char := range chars {
		if char.UUID() == hueLightCharUUID {
			hc.lightChar = char
			foundLight = true
		} else if char.UUID() == hueBrightnessCharUUID {
			hc.brightnessChar = char
		}
	}

	if !foundLight {
		return fmt.Errorf("light control characteristic not found")
	}

	return nil
}

func (hc *HueController) TurnOn() error {
	_, err := hc.lightChar.Write([]byte{0x01})
	return err
}

func (hc *HueController) TurnOff() error {
	_, err := hc.lightChar.Write([]byte{0x00})
	return err
}

func (hc *HueController) SetBrightness(brightness int) error {
	if brightness < 0 || brightness > 100 {
		return fmt.Errorf("brightness must be 0-100")
	}

	value := uint8(float64(brightness)*253.0/100.0 + 1.0)
	_, err := hc.brightnessChar.Write([]byte{value})
	return err
}

func (hc *HueController) Disconnect() error {
	if hc.connected {
		hc.connected = false
		return hc.device.Disconnect()
	}
	return nil
}

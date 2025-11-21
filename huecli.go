package main

import (
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"tinygo.org/x/bluetooth"
)

type deviceOperation func(*HueController) error

func executeDeviceOperation(controller *HueController, addr string, opName string, operation deviceOperation) error {
	fmt.Printf("💡[%s]: %s\n", addr, opName)

	if err := controller.ConnectByAddress(addr); err != nil {
		fmt.Printf("⚠️ [%s] Failed to connect: %v\n", addr, err)
		return err
	}

	if err := operation(controller); err != nil {
		fmt.Printf("⚠️ [%s] Failed: %v\n", addr, err)
		return err
	}

	fmt.Printf("✓ [%s] Success\n", addr)
	return nil
}

func executeParallel(controller *HueController, addresses []string, opName string, operation deviceOperation) {
	var wg sync.WaitGroup

	for _, addr := range addresses {
		wg.Add(1)
		go func(address string) {
			defer wg.Done()
			executeDeviceOperation(controller, address, opName, operation)
		}(addr)
	}

	wg.Wait()
}

func printUsage() {
	fmt.Println("Philips Hue BLE Controller")
	fmt.Println("Usage:")
	fmt.Println("  huecli scan")
	fmt.Println("  huecli on <device_addr> [device_addr...]")
	fmt.Println("  huecli off <device_addr> [device_addr...]")
	fmt.Println("  huecli brightness <level> <device_addr> [device_addr...]")
	fmt.Println("\nExamples:")
	fmt.Println("  huecli scan")
	fmt.Println("  huecli on AA:BB:CC:DD:EE:FF")
	fmt.Println("  huecli off AA:BB:CC:DD:EE:FF 11:22:33:44:55:66")
	fmt.Println("  huecli brightness 50 AA:BB:CC:DD:EE:FF")
	fmt.Println("\nNote: On macOS, addresses will be UUIDs instead of MAC addresses")
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	adapter := bluetooth.DefaultAdapter
	err := adapter.Enable()
	if err != nil {
		fmt.Errorf("failed to enable BLE adapter: %w", err)
		os.Exit(1)
	}

	controller := NewHueController(adapter)

	switch command {
	case "scan":
		if err := controller.ScanDevices(10 * time.Second); err != nil {
			log.Fatalf("Scan failed: %v", err)
		}

	case "on":
		if len(os.Args) < 3 {
			fmt.Println("Error: Please specify at least one device address")
			printUsage()
			os.Exit(1)
		}
		addresses := os.Args[2:]
		executeParallel(controller, addresses, "Turning ON", func(hc *HueController) error {
			return hc.TurnOn()
		})

	case "off":
		if len(os.Args) < 3 {
			fmt.Println("Error: Please specify at least one device address")
			printUsage()
			os.Exit(1)
		}
		addresses := os.Args[2:]
		executeParallel(controller, addresses, "Turning OFF", func(hc *HueController) error {
			return hc.TurnOff()
		})

	case "brightness":
		if len(os.Args) < 4 {
			fmt.Println("Error: Please specify brightness level and at least one device address")
			fmt.Println("Usage: huecli brightness <0-100> <device_addr> [device_addr...]")
			os.Exit(1)
		}

		var brightness int
		_, err := fmt.Sscanf(os.Args[2], "%d", &brightness)
		if err != nil || brightness < 0 || brightness > 100 {
			fmt.Println("Error: Brightness must be a number between 0 and 100")
			os.Exit(1)
		}

		addresses := os.Args[3:]
		executeParallel(controller, addresses, fmt.Sprintf("Setting brightness to %d%%", brightness), func(hc *HueController) error {
			return hc.SetBrightness(brightness)
		})

	default:
		fmt.Printf("Error: Unknown command '%s'\n\n", command)
		printUsage()
		os.Exit(1)
	}

	defer controller.Disconnect()
}

package main

import (
    "bufio"
    "context"
    "fmt"
    "os"
    "strconv"
    "strings"

    "github.com/google/gopacket"
    "github.com/google/gopacket/pcap"
)

func Capture(ctx context.Context, device string) error {
    fmt.Println("\nCapturing packets on:", device)
    fmt.Println("Press CTRL+C to stop capturing.")

    handle, err := pcap.OpenLive(device, 1600, true, pcap.BlockForever)
    if err != nil {
        return err
    }
    defer handle.Close()

    packetSource := gopacket.NewPacketSource(handle, handle.LinkType())

    // Initialize packet statistics
    stats := NewPacketStatistics()

    for packet := range packetSource.PacketsCtx(ctx) {
        info := Decode(packet)

        // Record packet information
        stats.Record(info)

        PrintPacket(info)
    }

    // Display statistics after capture ends
    stats.PrintSummary()

    return nil
}

func PromptForDevice() (string, error) {
	devices, err := pcap.FindAllDevs()
	if err != nil {
		return "", err
	}
	if len(devices) == 0 {
		return "", ErrNoNetworkInterface
	}

	fmt.Println("\nAvailable Network Interfaces:")
	for i, device := range devices {
		fmt.Printf("%d. %s\n", i, device.Name)
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("Which device would you like to scan?")
		if !scanner.Scan() || scanner.Err() != nil {
			fmt.Println("Failed to scan your input, please try again.")
		}

		input := strings.TrimSpace(scanner.Text())
		val, err := strconv.Atoi(input)
		if err == nil && val >= 0 && val < len(devices) {
			return devices[val].Name, nil
		}

		fmt.Println("Invalid input.")
	}
}

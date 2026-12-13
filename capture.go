package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	gopacket "github.com/google/gopacket"
	pcap "github.com/google/gopacket/pcap"
)

func Capture(device string) error {
	fmt.Println("\nCapturing packets on:", device)

	// Open the network interface
	handle, err := pcap.OpenLive(device, 1600, true, pcap.BlockForever)
	if err != nil {
		return err
	}
	defer handle.Close()

	packetSource := gopacket.NewPacketSource(handle, handle.LinkType())
	for packet := range packetSource.Packets() {
		info := Decode(packet)
		PrintPacktet(info)
	}

	return nil
}

func PromptForDevice() (string, error) {
	// Find available network interfaces
	devices, err := pcap.FindAllDevs()
	if err != nil {
		return "", err
	}
	if len(devices) == 0 {
		return "", err
	}

	fmt.Println("\nAvailable Network Interfaces:")
	for i, device := range devices {
		fmt.Printf("%d. %s\n", i, device.Name)
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("Which device would you like to scan?")
		if !scanner.Scan() || scanner.Err() != nil {
			fmt.Println("Error scanning your input, please try again.")
		}

		input := strings.TrimSpace(scanner.Text())
		val, err := strconv.Atoi(input)
		if err == nil && val >= 0 && val < len(devices) {
			return devices[val].Name, nil
		}

		fmt.Println("Invalid input.")
	}
}

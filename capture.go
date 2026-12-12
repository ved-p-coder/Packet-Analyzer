package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	gopacket "github.com/google/gopacket"
	pcap "github.com/google/gopacket/pcap"
)

func Capture() {
	// Find available network interfaces
	devices, err := pcap.FindAllDevs()
	if err != nil {
		log.Fatal(err)
	}
	if len(devices) == 0 {
		log.Fatal("No network interfaces found")
	}

	fmt.Println("\nAvailable Network Interfaces:")
	for i, device := range devices {
		fmt.Printf("%d. %s\n", i, device.Name)
	}

	device := getDevice(devices)

	fmt.Println("\nCapturing packets on:", device)

	// Open the network interface
	handle, err := pcap.OpenLive(device, 1600, true, pcap.BlockForever)
	if err != nil {
		log.Fatal(err)
	}
	defer handle.Close()

	packetSource := gopacket.NewPacketSource(handle, handle.LinkType())
	for packet := range packetSource.Packets() {
		Decode(packet)
	}
}

func getDevice(devices []pcap.Interface) string {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("Which device would you like to scan?")
		if !scanner.Scan() || scanner.Err() != nil {
			fmt.Println("Error scanning your input.")
		}

		input := strings.TrimSpace(scanner.Text())
		val, err := strconv.Atoi(input)
		if err == nil && val >= 0 && val < len(devices) {
			return devices[val].Name
		}

		fmt.Println("Invalid input.")
	}
}

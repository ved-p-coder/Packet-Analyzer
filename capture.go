package main

import (
    "fmt"
    "log"

    "github.com/google/gopacket"
    "github.com/google/gopacket/pcap"
)

func startcapture() {
  
  // Find available network interfaces
  devices, err := pcap.FindAllDevs()
    if err != nil {
      log.Fatal(err)
    }

  if len(devices) == 0 {
    log.Fatal("No network interfaces found")
  }

  // Display available interfaces
  fmt.Println("\nAvailable Network Interfaces:")
  for i, device := range devices {
    fmt.Printf("%d. %s\n", i+1, device.Name)
  }

  // Use the first available interface for now
  device := devices[0].Name

  fmt.Println("\nCapturing packets on:", device)

  // Open the network interface
  handle, err := pcap.OpenLive(device, 1600, true, pcap.BlockForever)
  if err != nil {
    log.Fatal(err)
  }
  defer handle.Close()

  // Start reading packets
  packetSource := gopacket.NewPacketSource(handle, handle.LinkType())

  for packet := range packetSource.Packets() {
    decodePacket(packet)
  }
}

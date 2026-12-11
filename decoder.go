package main

import (
  
  "fmt"

  "github.com/google/gopacket"
  
)

func decodePacket() {
  fmt.Println("PACKET")

  // Extract network layer information
  networkLayer := packet.NetworkLayer()

  if networkLayer != nil {
    fmt.Println("Source IP:", networkLayer.NetworkFlow().Src())
    fmt.Println("Destination IP:", networkLayer.NetworkFlow().Dst())
  }

  // Extract transport layer information
  transportLayer := packet.TransportLayer()

  if transportLayer != nil {
    fmt.Println("Protocol:", transportLayer.LayerType())
    fmt.Println("Source Port:", transportLayer.TransportFlow().Src())
    fmt.Println("Destination Port:", transportLayer.TransportFlow().Dst())
  }

  fmt.Println("Packet Size:", len(packet.Data()), "bytes")
}

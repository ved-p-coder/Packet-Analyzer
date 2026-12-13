package main

import (
	"fmt"

	gopacket "github.com/google/gopacket"
)

type PacketInfo struct {
	SourceIP        gopacket.Endpoint
	DestinationIP   gopacket.Endpoint
	SourcePort      gopacket.Endpoint
	DestinationPort gopacket.Endpoint
	Protocol        gopacket.LayerType
	Size            int
}

func Decode(packet gopacket.Packet) {
	fmt.Println()

	networkLayer := packet.NetworkLayer()
	if networkLayer != nil {
		fmt.Println("Source IP:", networkLayer.NetworkFlow().Src())
		fmt.Println("Destination IP:", networkLayer.NetworkFlow().Dst())
	}

	transportLayer := packet.TransportLayer()
	if transportLayer != nil {
		fmt.Println("Protocol:", transportLayer.LayerType())
		fmt.Println("Source Port:", transportLayer.TransportFlow().Src())
		fmt.Println("Destination Port:", transportLayer.TransportFlow().Dst())
	}

	fmt.Println("Packet Size:", len(packet.Data()), "bytes")
}

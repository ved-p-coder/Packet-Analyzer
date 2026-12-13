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

func Decode(packet gopacket.Packet) PacketInfo {
	info := PacketInfo{}

	networkLayer := packet.NetworkLayer()
	if networkLayer != nil {
		info.SourceIP = networkLayer.NetworkFlow().Src()
		info.DestinationIP = networkLayer.NetworkFlow().Dst()
	}

	transportLayer := packet.TransportLayer()
	if transportLayer != nil {
		info.Protocol = transportLayer.LayerType()
		info.SourcePort = transportLayer.TransportFlow().Src()
		info.DestinationPort = transportLayer.TransportFlow().Dst()
	}

	info.Size = len(packet.Data())

	return info
}

func PrintPacktet(info PacketInfo) {
    fmt.Println()
    fmt.Println("Source IP:", info.SourceIP)
    fmt.Println("Destination IP:", info.DestinationIP)
    fmt.Println("Protocol:", info.Protocol)
    fmt.Println("Source Port:", info.SourcePort)
    fmt.Println("Destination Port:", info.DestinationPort)
    fmt.Println("Packet Size:", info.Size, "bytes")
}

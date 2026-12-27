package main

import (
	"fmt"
	"sort"
)

type PacketStatistics struct {
	TotalPackets   int
	TotalBytes     int
	ProtocolCounts map[string]int
}

// Create a new statistics tracker
func NewPacketStatistics() *PacketStatistics {
	return &PacketStatistics{
		ProtocolCounts: make(map[string]int),
	}
}

// Record information about each captured packet
func (stats *PacketStatistics) Record(info PacketInfo) {
	stats.TotalPackets++
	stats.TotalBytes += info.Size

	protocol := info.Protocol.String()
	stats.ProtocolCounts[protocol]++
}

// Display the final statistics
func (stats *PacketStatistics) PrintSummary() {
	fmt.Println("CAPTURE SUMMARY")

	fmt.Println("Total Packets:", stats.TotalPackets)
	fmt.Println("Total Data Captured:", stats.TotalBytes, "bytes")

	fmt.Println("\nProtocol Distribution:")

	// Sort protocol names for consistent output
	protocols := make([]string, 0, len(stats.ProtocolCounts))

	for protocol := range stats.ProtocolCounts {
		protocols = append(protocols, protocol)
	}

	sort.Strings(protocols)

	for _, protocol := range protocols {
		fmt.Printf("%s: %d packets\n",
			protocol,
			stats.ProtocolCounts[protocol])
	}

	fmt.Println("=====================================")
}

package main

import (
	"fmt"
)

func main() {
	fmt.Println("GO PACKET ANALYZER")

	device, err := PromptForDevice()
	if err != nil {
		fmt.Printf("unexpected error during the device prompt process: %v\n", err)
		return
	}
	err = Capture(device)
	if err != nil {
		fmt.Printf("unexpected error during capture process: %v\n", err)
		return
	}
}

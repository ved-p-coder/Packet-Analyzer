package main

import "fmt"

func main() {
	fmt.Println("GO PACKET ANALYZER")

	device := PromptForDevice()
	Capture(device)
}

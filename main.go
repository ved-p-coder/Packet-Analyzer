package main

import (
    "context"
    "fmt"
    "os"
    "os/signal"
)

func main() {
    fmt.Println("GO PACKET ANALYZER")

    device, err := PromptForDevice()
    if err != nil {
        fmt.Printf("unexpected error during the device prompt process: %v\n", err)
        return
    }

    // Listen for CTRL+C
    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
    defer stop()

    err = Capture(ctx, device)
    if err != nil {
        fmt.Printf("unexpected error during capture process: %v\n", err)
        return
    }
}

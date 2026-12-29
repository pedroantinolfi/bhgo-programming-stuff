package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	startTime := time.Now()
	ports, err := Scan("127.0.0.1", 1, 56000, 20, 500*time.Millisecond)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	elapsed := time.Since(startTime)

	if len(ports) == 0 {
		fmt.Println("scan didn't find any open ports")
	} else {
		for _, port := range ports {
			fmt.Printf("%d open\n", port)
		}
	}

	fmt.Printf("elapsed: %s\n", elapsed)
}

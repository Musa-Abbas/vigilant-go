package main

import (
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

func worker(ports chan int, wg *sync.WaitGroup) {
	for p := range ports {
		address := fmt.Sprintf("scanme.nmap.org:%d", p)
		conn, err := net.DialTimeout("tcp", address, 500*time.Millisecond)

		if err != nil {
			wg.Done()
			continue
		}

		// --- NEW: Banner Grabbing ---
		// Set a deadline so we don't hang if the service doesn't talk back
		conn.SetReadDeadline(time.Now().Add(time.Second * 1))

		// Some services wait for you to say something first
		fmt.Fprintf(conn, "GET / HTTP/1.0\r\n\r\n")

		buffer := make([]byte, 1024)
		n, _ := conn.Read(buffer) // Read the response

		if n > 0 {
			banner := string(buffer[:n])
			lines := strings.Split(banner, "\r\n")
			serverHeader := "Unknown Service"

			// Check for SSH identification (usually the first line)
			if strings.Contains(banner, "SSH-") {
				serverHeader = lines[0]
			} else {
				// Look for the "Server:" line in HTTP responses
				for _, line := range lines {
					if strings.HasPrefix(line, "Server:") {
						serverHeader = strings.TrimPrefix(line, "Server: ")
						break
					}
				}
			}
			fmt.Printf("%-10d | %-25s\n", p, serverHeader)
		}
		// ----------------------------

		conn.Close()
		wg.Done()
	}
}

func main() {
	ports := make(chan int, 100) // The conveyor belt
	var wg sync.WaitGroup        // The counter to track finished work

	// 1. Start 100 workers (The "Scaling" UpGuard likes to see)
	for i := 0; i < 100; i++ {
		go worker(ports, &wg)
	}

	// 2. Send ports 1 to 1024 down the belt
	start := time.Now()
	for i := 1; i <= 1024; i++ {
		wg.Add(1)
		ports <- i
	}

	wg.Wait()
	close(ports)

	duration := time.Since(start)
	fmt.Printf("\nScan finished in %s\n", duration)
}

package main

import (
	"errors"
	"net"
	"sort"
	"strconv"
	"sync"
	"time"
)

func worker(host string, ports <-chan int, results chan<- int, wg *sync.WaitGroup, timeout time.Duration) {
	defer wg.Done()
	for p := range ports {
		address := net.JoinHostPort(host, strconv.Itoa(p))

		conn, err := net.DialTimeout("tcp", address, timeout*time.Millisecond)
		if err != nil {
			continue
		}

		conn.Close()

		results <- p
	}
}

func waitAndClose(wg *sync.WaitGroup, results chan<- int) {
	wg.Wait()
	close(results)
}

func production(ports chan<- int, start, end int) {
	defer close(ports)
	for i := start; i <= end; i++ {
		ports <- i
	}
}

func Scan(host string, start, end, workers int, timeout time.Duration) ([]int, error) {
	if timeout <= 0 {
		return nil, errors.New("timeout cannot be minor than 1")
	}
	if host == "" {
		return nil, errors.New("invalid host")
	}
	if start < 1 || end > 65535 {
		return nil, errors.New("invalid (start and/or end) parameters")
	}
	if start > end {
		return nil, errors.New("start parameter cannot be greater than end...")
	}
	if workers < 1 {
		return nil, errors.New("scan needs at least 1 worker")
	}

	totalPorts := (end - start) + 1

	if workers > totalPorts {
		workers = totalPorts // evita goroutines innecesarias
	}

	var wg sync.WaitGroup

	// Canal CON buffer (n of workers): deja guardar hasta (n of workers) sin bloquear a quien envía.
	ports := make(chan int, workers)

	// Canal SIN buffer: cada envío y cada lectura tienen que encontrarse al mismo tiempo.
	results := make(chan int)

	// Slice donde se van a ir acumulando solo los puertos abiertos.
	var openports []int

	wg.Add(workers)

	for i := 0; i < workers; i++ {
		go worker(host, ports, results, &wg, timeout)
	}

	go production(ports, start, end)

	go waitAndClose(&wg, results)

	for port := range results {
		openports = append(openports, port)
	}

	// Ordena de menor a mayor porque los workers terminan en cualquier orden según la red.
	sort.Ints(openports)

	return openports, nil
}

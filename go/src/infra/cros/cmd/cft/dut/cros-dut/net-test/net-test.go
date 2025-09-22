package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	const numRuns = 1000
	failures := 0

	for i := range numRuns {
		fmt.Printf("--- Run %d/%d ---\n", i+1, numRuns)
		if !runSingleTest() {
			failures++
		}
	}

	log.Printf("--- Test Complete ---")
	log.Printf("Total runs: %d", numRuns)
	log.Printf("Failures:   %d", failures)

	if failures > 0 {
		// Exit with a non-zero code to indicate failure
		os.Exit(1)
	}
}

func runSingleTest() bool {
	socketName := filepath.Join(os.TempDir(), "test.sock")
	// Clean up any old socket file.
	os.Remove(socketName)

	listener, err := net.Listen("unix", socketName)
	if err != nil {
		log.Printf("failed to create listener: %v", err)
		return false
	}
	defer listener.Close()
	defer os.Remove(socketName)

	// Goroutine to accept a connection so the test doesn't hang
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			// This might happen if the main function exits and closes the listener
			// before a connection is accepted. It's not a failure of the test itself.
			return
		}
		conn.Close()
	}()

	cmd := exec.Command("./net-test/test-connection", socketName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("test-connection failed on run: %v", err)
		log.Printf("Output:\n%s", string(output))
		return false
	}

	return true
}

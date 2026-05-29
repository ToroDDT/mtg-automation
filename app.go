package main

import (
	"fmt"
	"os"
	"os/exec"
)

type Mtg struct {
	Run func()
}

func startPythonOcr() {
	venvPython := "/Users/ddt/Code/java/farewell-mtg/mtg-scanner/.venv/bin/python3"
	scriptPath := "/Users/ddt/Code/java/farewell-mtg/mtg-scanner/grpc_server.py"

	pyCmd := exec.Command(venvPython, scriptPath, "--port", "50051")
	pyCmd.Dir = "/Users/ddt/Code/java/farewell-mtg/mtg-scanner"

	pyCmd.Stdout = os.Stdout
	pyCmd.Stderr = os.Stderr

	pyErr := pyCmd.Start()
	if pyErr != nil {
		fmt.Printf("Error starting Python server: %v\n", pyErr)
		return
	}
	fmt.Println("Python gRPC server started in background...")
}

func startMtgApplication() {
	cmd := exec.Command("mvn", "spring-boot:run")
	cmd.Dir = "/Users/ddt/Code/java/farewell-mtg/mtg-deckbuilder"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Println("Starting Maven Spring Boot application...")
	mvnErr := cmd.Run()
	if mvnErr != nil {
		fmt.Printf("Error executing maven command: %v\n", mvnErr)
		return
	}
}

func startProgram() {
	// go updatePrices()
	startPythonOcr()
	startMtgApplication()
}

// Fixed function signature and field mapping
func newMtg() Mtg {
	return Mtg{
		Run: startProgram,
	}
}

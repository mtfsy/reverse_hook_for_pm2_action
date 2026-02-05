package main

import (
	"fmt"
	"log"
	"os/exec"
	"strings"
	"github.com/gin-gonic/gin"
)

// Define your authentication header and value
const (
	AuthHeaderName  = ""
	AuthHeaderValue = "" // **CHANGE THIS TO A STRONG, SECURE VALUE**
)

func main() {
	// Set Gin to ReleaseMode for production (optional, removes debug logging)
	// gin.SetMode(gin.ReleaseMode)

	router := gin.Default()

	// Define the /execute endpoint
	router.GET("/flush-pm2", executeScript) // Using GET as per your curl example, but POST is often preferred for execution

	// Start the server
	// Listen on localhost:8080 as per the Python Flask example for proxying
	if err := router.Run("localhost:8086"); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}

// executeScript handles requests to the /execute endpoint
func executeScript(c *gin.Context) {
	// 1. Authentication Check
	providedToken := c.GetHeader(AuthHeaderName)

	if providedToken == "" {
		c.JSON(401, gin.H{"error": fmt.Sprintf("Missing %s header", AuthHeaderName)})
		return
	}

	if providedToken != AuthHeaderValue {
		c.JSON(401, gin.H{"error": "Unauthorized: Invalid token"})
		return
	}

	// 2. Execute the bash script
	cmd := exec.Command("pm2", "flush")
	//cmd := exec.Command("pwd")
	// Capture stdout and stderr
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run() // cmd.Run() waits for the command to finish

	if err != nil {

		// Handle other execution errors (e.g., non-zero exit code from script)
		errMsg := fmt.Sprintf("Script execution failed: %v", err)
		if exitErr, ok := err.(*exec.ExitError); ok {
			errMsg = fmt.Sprintf("Script execution failed with exit code %d", exitErr.ExitCode())
		}

		c.JSON(500, gin.H{
			"status":      "error",
			"message":     errMsg,
			"stdout":      stdout.String(),
			"stderr":      stderr.String(),
		})
		return
	}

	// 3. Return the output
	c.JSON(200, gin.H{
		"status": "success",
		"output": stdout.String(),
		"error":  stderr.String(), // stderr will be empty on success, but good to include
	})
}

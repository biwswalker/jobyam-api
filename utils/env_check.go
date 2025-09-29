package utils

import (
	"fmt"
	"os"
)

// CheckEnvVariables prints out environment variables to help debug configuration issues
func CheckEnvVariables() {
	fmt.Println("=== Environment Variables Check ===")

	// S3 variables
	checkAndPrintEnv("s3.bucket")
	checkAndPrintEnv("s3.region")
	checkAndPrintEnv("s3.accessKey")
	checkAndPrintEnv("s3.secretKey")
	checkAndPrintEnv("s3.sessionToken")
	checkAndPrintEnv("s3.endpoint")

	// Check standard AWS environment variables
	checkAndPrintEnv("AWS_ACCESS_KEY_ID")
	checkAndPrintEnv("AWS_SECRET_ACCESS_KEY")
	checkAndPrintEnv("AWS_REGION")

	fmt.Println("=== End of Environment Check ===")
}

// checkAndPrintEnv checks if an environment variable exists and prints its value (or [NOT SET] if not found)
func checkAndPrintEnv(name string) {
	value := os.Getenv(name)
	status := "SET"
	if value == "" {
		status = "NOT SET"
		value = "[EMPTY]"
	} else if name == "s3.secretKey" || name == "s3.secret" || name == "s3.accessKey" || name == "AWS_SECRET_ACCESS_KEY" {
		// Don't print full secrets
		if len(value) > 4 {
			value = value[:4] + "..." + value[len(value)-4:]
		} else {
			value = "****"
		}
	}

	fmt.Printf("%-25s: %s (%s)\n", name, value, status)
}

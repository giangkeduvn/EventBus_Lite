package main

import (
	"fmt"
	"os"
)

const appVersion = "0.2.2"

func main() {
	fmt.Printf("%s v%s (pid=%d)\n", "EventBus_Lite", appVersion, os.Getpid())
}

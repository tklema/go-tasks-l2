package main

import (
	"fmt"
	"os"

	"github.com/beevik/ntp"
)

func main() {

	ntpTime, err := ntp.Time("0.beevik-ntp.pool.ntp.org")

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error during the calculation time: %v", err)
		os.Exit(1)
	}

	fmt.Printf("current time: %v", ntpTime)
}

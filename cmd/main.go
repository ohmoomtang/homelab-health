package main

import (
	"flag"
	"fmt"
	"os"

	"oot.me/homelab-health/internal/checker"
	"oot.me/homelab-health/internal/config"
	"oot.me/homelab-health/internal/formatter"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()
	file, err := os.Open(*configPath)
	defer file.Close()
	if err != nil {
		fmt.Println("Error openning file : " + err.Error())
		os.Exit(1)
	}
	services, err := config.LoadData(file)
	if err != nil {
		fmt.Println("Error loading config : " + err.Error())
		os.Exit(1)
	}
	results, err := checker.CheckServices(services)
	if err != nil {
		fmt.Println("Error checking services : " + err.Error())
		os.Exit(1)
	}
	fmt.Println(formatter.FormatOutput(results))
	os.Exit(0)
}

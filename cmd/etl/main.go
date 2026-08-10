package main

import (
	"flag"
	"fmt"
	"os"

	"GoETLProject/internal/config"
	"GoETLProject/internal/etl"
)

func main() {
	configPath := flag.String("config", "configuration.ini", "path to configuration.ini")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	if err := etl.Run(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "etl run failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("ETL completed successfully")
}

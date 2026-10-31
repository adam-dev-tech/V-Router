// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright (C) 2026 Adam

package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

var (
	noColor = os.Getenv("NO_COLOR") != ""
	isTTY   = isTerminal(os.Stdout)
)

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

func shouldUseColor() bool {
	if noColor {
		return false
	}
	if !isTTY {
		return false
	}
	return true
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	outputFormat := "table"
	for i := 0; i < len(os.Args); i++ {
		if os.Args[i] == "--output" && i+1 < len(os.Args) {
			outputFormat = os.Args[i+1]
			break
		}
		if strings.HasPrefix(os.Args[i], "--output=") {
			outputFormat = strings.Split(os.Args[i], "=")[1]
			break
		}
	}

	switch cmd {
	case "interface":
		if len(os.Args) >= 3 && os.Args[2] == "list" {
			handleInterfaceList(outputFormat)
			return
		}
	case "system":
		if len(os.Args) >= 3 && os.Args[2] == "status" {
			handleSystemStatus(outputFormat)
			return
		}
	}

	printUsage()
	os.Exit(1)
}

func printUsage() {
	fmt.Println("Usage: vrouterctl <command> [options]")
	fmt.Println("Commands:")
	fmt.Println("  interface list [--output table|json|csv]")
	fmt.Println("  system status [--output table|json|csv]")
}

func handleInterfaceList(format string) {
	client := &UbusClient{}
	interfaces, err := ListInterfaces(context.Background(), client)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	switch format {
	case "json":
		data, _ := json.MarshalIndent(interfaces, "", "  ")
		fmt.Println(string(data))
	case "csv":
		w := csv.NewWriter(os.Stdout)
		w.Write([]string{"name", "up", "address"})
		for _, iface := range interfaces {
			w.Write([]string{iface.Name, fmt.Sprintf("%t", iface.Up), iface.Address})
		}
		w.Flush()
	default: // table
		rows := make([]Row, 0, len(interfaces))
		for _, iface := range interfaces {
			state := "up"
			if !iface.Up {
				state = "down"
			}
			rows = append(rows, Row{
				Values: []string{iface.Name, state, iface.Address},
			})
		}
		headers := []string{"Interface", "State", "Address"}
		out, err := RenderTable(headers, rows, 120, shouldUseColor())
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Print(out)
	}
}

func handleSystemStatus(format string) {
	status := map[string]interface{}{
		"hostname": "vrouter",
		"uptime":   "1h 23m",
		"version":  "V-Router 1.0",
	}

	switch format {
	case "json":
		data, _ := json.MarshalIndent(status, "", "  ")
		fmt.Println(string(data))
	case "csv":
		w := csv.NewWriter(os.Stdout)
		for k, v := range status {
			w.Write([]string{k, fmt.Sprintf("%v", v)})
		}
		w.Flush()
	default: // table
		rows := []Row{
			{Values: []string{"Hostname", "vrouter"}},
			{Values: []string{"Uptime", "1h 23m"}},
			{Values: []string{"Version", "V-Router 1.0"}},
		}
		headers := []string{"Property", "Value"}
		out, err := RenderTable(headers, rows, 120, shouldUseColor())
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Print(out)
	}
}

// UbusClient stub
type UbusClient struct{}

func (c *UbusClient) Call(path, method string, args map[string]interface{}) (map[string]interface{}, error) {
	return map[string]interface{}{}, nil
}

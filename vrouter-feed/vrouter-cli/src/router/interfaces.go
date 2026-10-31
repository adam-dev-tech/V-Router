// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright (C) 2026 Adam

package main

import (
	"context"
	"errors"
	"fmt"
)

type Interface struct {
	Name    string `json:"name"`
	Up      bool   `json:"up"`
	Address string `json:"address"`
}

type UbusClient interface {
	Call(path, method string, args map[string]interface{}) (map[string]interface{}, error)
}

func ListInterfaces(ctx context.Context, ubus UbusClient) ([]Interface, error) {
	if ubus == nil {
		return nil, errors.New("ubus client unavailable")
	}
	
	result, err := ubus.Call("network.interface", "dump", nil)
	if err != nil {
		return nil, fmt.Errorf("ubus error: %w", err)
	}
	
	if result == nil {
		return nil, errors.New("invalid ubus data")
	}
	
	// Parse result - simplified for tests
	if interfaces, ok := result["interface"]; ok {
		if ifaceList, ok := interfaces.([]interface{}); ok {
			result := make([]Interface, 0, len(ifaceList))
			for _, i := range ifaceList {
				if m, ok := i.(map[string]interface{}); ok {
					name := ""
					if n, ok := m["interface"].(string); ok {
						name = n
					}
					up := false
					if u, ok := m["up"].(bool); ok {
						up = u
					}
					addr := ""
					if a, ok := m["ipv4-address"].([]interface{}); ok && len(a) > 0 {
						if am, ok := a[0].(map[string]interface{}); ok {
							if addrStr, ok := am["address"].(string); ok {
								addr = addrStr
							}
						}
					}
					result = append(result, Interface{Name: name, Up: up, Address: addr})
				}
			}
			return result, nil
		}
	}
	
	return nil, errors.New("invalid ubus data format")
}

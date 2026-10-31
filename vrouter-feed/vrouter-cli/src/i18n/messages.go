// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright (C) 2026 Adam

package main

import (
	"os"
	"strings"
)

var locale = os.Getenv("LANG")

func GetMessage(key string) string {
	// Check if Indonesian locale
	if strings.Contains(locale, "id") || strings.Contains(locale, "ID") {
		if msg, ok := messagesID[key]; ok {
			return msg
		}
	}
	// Fallback to English
	if msg, ok := messagesEN[key]; ok {
		return msg
	}
	return key
}

var messagesEN = map[string]string{
	"interface": "Interface",
	"state":      "State",
	"address":    "Address",
	"hostname":   "Hostname",
	"uptime":     "Uptime",
	"version":    "Version",
	"up":         "up",
	"down":       "down",
}

var messagesID = map[string]string{
	"interface": "Antarmuka",
	"state":      "Status",
	"address":    "Alamat",
	"hostname":   "Nama Host",
	"uptime":     "Waktu Aktif",
	"version":    "Versi",
	"up":         "aktif",
	"down":       "mati",
}

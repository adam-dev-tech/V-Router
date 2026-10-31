// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright (C) 2026 Adam

package main

import (
	"errors"
	"fmt"
	"strings"
)

type Row struct {
	Values []string
}

func RenderTable(headers []string, rows []Row, terminalWidth int, color bool) (string, error) {
	if terminalWidth < 40 {
		terminalWidth = 40
	}
	
	if len(headers) == 0 {
		return "", errors.New("headers required")
	}
	
	// Calculate column widths
	colWidths := make([]int, len(headers))
	for i, h := range headers {
		colWidths[i] = len([]rune(h))
	}
	
	for _, row := range rows {
		for i, v := range row.Values {
			if i < len(colWidths) {
				if w := len([]rune(v)); w > colWidths[i] {
					colWidths[i] = w
				}
			}
		}
	}
	
	// Adjust for narrow terminals
	totalWidth := 0
	for _, w := range colWidths {
		totalWidth += w + 3 // +3 for " | "
	}
	totalWidth-- // remove last separator
	
	if totalWidth > terminalWidth {
		// Simple truncation for narrow terminals
		excess := totalWidth - terminalWidth
		for i := len(colWidths) - 1; i >= 0 && excess > 0; i-- {
			reduction := excess + 3
			if colWidths[i] > reduction {
				colWidths[i] -= reduction
				excess = 0
			} else {
				excess -= (colWidths[i] - 3)
				colWidths[i] = 3
			}
		}
	}
	
	var sb strings.Builder
	// Top border
	sb.WriteString("+" + strings.Repeat("-", colWidths[0]+2))
	for i := 1; i < len(colWidths); i++ {
		sb.WriteString("+" + strings.Repeat("-", colWidths[i]+2))
	}
	sb.WriteString("+\n")
	
	// Headers
	sb.WriteString("|")
	for i, h := range headers {
		display := h
		if len([]rune(display)) > colWidths[i] {
			runes := []rune(display)
			display = string(runes[:colWidths[i]])
		}
		if color {
			sb.WriteString(fmt.Sprintf(" \033[36m%-*s\033[0m |", colWidths[i], display))
		} else {
			sb.WriteString(fmt.Sprintf(" %-*s |", colWidths[i], display))
		}
	}
	sb.WriteString("\n")
	
	// Separator
	sb.WriteString("+" + strings.Repeat("-", colWidths[0]+2))
	for i := 1; i < len(colWidths); i++ {
		sb.WriteString("+" + strings.Repeat("-", colWidths[i]+2))
	}
	sb.WriteString("+\n")
	
	// Rows
	for _, row := range rows {
		sb.WriteString("|")
		for i, v := range row.Values {
			if i >= len(colWidths) {
				break
			}
			display := v
			if len([]rune(display)) > colWidths[i] {
				runes := []rune(display)
				display = string(runes[:colWidths[i]])
			}
			if color {
				// Color based on value
				if v == "up" || strings.Contains(strings.ToLower(v), "healthy") {
					sb.WriteString(fmt.Sprintf(" \033[32m%-*s\033[0m |", colWidths[i], display))
				} else if v == "down" || strings.Contains(strings.ToLower(v), "fail") {
					sb.WriteString(fmt.Sprintf(" \033[31m%-*s\033[0m |", colWidths[i], display))
				} else if strings.Contains(strings.ToLower(v), "warn") {
					sb.WriteString(fmt.Sprintf(" \033[33m%-*s\033[0m |", colWidths[i], display))
				} else {
					sb.WriteString(fmt.Sprintf(" %-*s |", colWidths[i], display))
				}
			} else {
				sb.WriteString(fmt.Sprintf(" %-*s |", colWidths[i], display))
			}
		}
		sb.WriteString("\n")
	}
	
	// Bottom border
	sb.WriteString("+" + strings.Repeat("-", colWidths[0]+2))
	for i := 1; i < len(colWidths); i++ {
		sb.WriteString("+" + strings.Repeat("-", colWidths[i]+2))
	}
	sb.WriteString("+\n")
	
	return sb.String(), nil
}

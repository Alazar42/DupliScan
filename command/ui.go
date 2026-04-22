package command

import (
	"fmt"
	"strings"
)

const (
	ansiReset  = "\033[0m"
	ansiBold   = "\033[1m"
	ansiCyan   = "\033[36m"
	ansiBlue   = "\033[34m"
	ansiGreen  = "\033[32m"
	ansiYellow = "\033[33m"
	ansiRed    = "\033[31m"
)

func paint(enabled bool, color string, text string) string {
	if !enabled {
		return text
	}
	return color + text + ansiReset
}

func printBanner(color bool) {
	art := []string{
		" ____             _ _  ____                  ",
		"|  _ \\ _   _ _ __ | (_)/ ___|  ___ __ _ _ __  ",
		"| | | | | | | '_ \\| | \\___ \\ / __/ _` | '_ \\ ",
		"| |_| | |_| | |_) | | |___) | (_| (_| | | | |",
		"|____/ \\__,_| .__/|_|_|____/ \\___\\__,_|_| |_|",
		"             |_|                               ",
	}

	for _, line := range art {
		fmt.Println(paint(color, ansiCyan+ansiBold, line))
	}
	fmt.Println(paint(color, ansiBlue, "Duplicate File Scanner"))
	fmt.Println()
}

func printSectionTitle(color bool, title string) {
	fmt.Println(paint(color, ansiBold+ansiBlue, title))
}

func printInfo(color bool, text string) {
	fmt.Println(paint(color, ansiCyan, text))
}

func printSuccess(color bool, text string) {
	fmt.Println(paint(color, ansiGreen, text))
}

func printWarning(color bool, text string) {
	fmt.Println(paint(color, ansiYellow, text))
}

func printError(color bool, text string) {
	fmt.Println(paint(color, ansiRed, text))
}

type progressBar struct {
	total   int
	current int
	enabled bool
	color   bool
}

func newProgressBar(total int, enabled bool, color bool) *progressBar {
	return &progressBar{total: total, current: 0, enabled: enabled, color: color}
}

func (p *progressBar) Increment() {
	if !p.enabled || p.total <= 0 {
		return
	}
	p.current++
	p.render()
}

func (p *progressBar) Finish() {
	if !p.enabled || p.total <= 0 {
		return
	}
	if p.current < p.total {
		p.current = p.total
		p.render()
	}
	fmt.Print("\n")
}

func (p *progressBar) render() {
	width := 28
	percent := float64(p.current) / float64(p.total)
	if percent > 1 {
		percent = 1
	}
	filled := int(percent * float64(width))
	var bar string
	if filled <= 0 {
		bar = strings.Repeat(".", width)
	} else if filled >= width {
		bar = strings.Repeat("=", width)
	} else {
		bar = strings.Repeat("=", filled-1) + ">" + strings.Repeat(".", width-filled)
	}
	line := fmt.Sprintf("\r[%s] %3.0f%% (%d/%d) scanning", bar, percent*100, p.current, p.total)
	if p.color {
		if filled <= 0 {
			line = "\r" + paint(true, ansiGreen, "[") + paint(true, ansiBlue, strings.Repeat(".", width)) + paint(true, ansiGreen, "]") + fmt.Sprintf(" %3.0f%% (%d/%d) scanning", percent*100, p.current, p.total)
		} else if filled >= width {
			line = "\r" + paint(true, ansiGreen, "[") + paint(true, ansiGreen, strings.Repeat("=", width)) + paint(true, ansiGreen, "]") + fmt.Sprintf(" %3.0f%% (%d/%d) scanning", percent*100, p.current, p.total)
		} else {
			line = "\r" + paint(true, ansiGreen, "[") + paint(true, ansiGreen, strings.Repeat("=", filled-1)) + paint(true, ansiYellow, ">") + paint(true, ansiBlue, strings.Repeat(".", width-filled)) + paint(true, ansiGreen, "]") + fmt.Sprintf(" %3.0f%% (%d/%d) scanning", percent*100, p.current, p.total)
		}
	}
	fmt.Print(line)
}

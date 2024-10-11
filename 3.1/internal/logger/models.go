package logger

import "github.com/fatih/color"

var (
	Cyan     = color.New(color.FgCyan).SprintFunc()
	Yellow   = color.New(color.FgYellow).SprintFunc()
	Red      = color.New(color.FgRed).SprintFunc()
	DarkRed  = color.New(color.FgHiRed).SprintFunc()
	DbgColor = color.New(color.FgMagenta).SprintFunc()
)

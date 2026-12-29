// Package collectors lists every collector.
package collectors

import "github.com/mostlybirds/chickadee/internal/collect"

// All has every collector.
var All = []collect.Collector{
	buildHealth,
	claudeCodeCost,
}

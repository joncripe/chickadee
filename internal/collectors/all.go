// Package collectors lists every collector.
package collectors

import "github.com/joncripe/chickadee/internal/collect"

// All has every collector.
var All = []collect.Collector{
	buildHealth,
	claudeCodeCost,
}

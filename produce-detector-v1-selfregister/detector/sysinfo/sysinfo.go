// Package sysinfo implements a detector that reports CPU and memory usage.
// Uses gopsutil for cross-platform OS introspection without cgo.
package sysinfo

import (
	"fmt"

	"github.com/example/produce-detector/detector"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
)

type SysinfoDetector struct{}

func (s *SysinfoDetector) Name() string { return "sysinfo" }

func (s *SysinfoDetector) Detect() string {
	cores, _ := cpu.Counts(true)
	pcts, _ := cpu.Percent(0, false)
	vm, _ := mem.VirtualMemory()

	cpuPct := 0.0
	if len(pcts) > 0 {
		cpuPct = pcts[0]
	}
	return fmt.Sprintf("CPU %d cores %.1f%% used | RAM %.1f GB %.1f%% used",
		cores, cpuPct, float64(vm.Total)/1e9, vm.UsedPercent)
}

func init() {
	detector.Register(&SysinfoDetector{})
}

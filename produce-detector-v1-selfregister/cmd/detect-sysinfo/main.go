package main

import (
	"github.com/example/produce-detector/detector"
	_ "github.com/example/produce-detector/detector/sysinfo"
)

func main() { detector.RunAll() }

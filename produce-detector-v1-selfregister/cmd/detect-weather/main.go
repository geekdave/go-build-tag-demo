package main

import (
	"github.com/example/produce-detector/detector"
	_ "github.com/example/produce-detector/detector/weather"
)

func main() { detector.RunAll() }

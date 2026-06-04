package main

import (
	"github.com/example/produce-detector/detector"
	_ "github.com/example/produce-detector/detector/iss"
)

func main() { detector.RunAll() }

package main

import (
	"github.com/example/produce-detector/detector"
	_ "github.com/example/produce-detector/detector/neo"
)

func main() { detector.RunAll() }

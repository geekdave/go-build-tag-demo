package main

import (
	"github.com/example/produce-detector/detector"
	_ "github.com/example/produce-detector/detector/moon"
)

func main() { detector.RunAll() }

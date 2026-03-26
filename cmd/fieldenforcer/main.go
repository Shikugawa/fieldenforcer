package main

import (
	"github.com/Shikugawa/fieldenforcer"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(fieldenforcer.Analyzer)
}

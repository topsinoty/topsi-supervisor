package main

import (
	"github.com/topsinoty/topsi-supervisor/adapters"
	"github.com/topsinoty/topsi-supervisor/core"
)

func init() {
	adapters.Export(core.New(adapters.Processes{}, adapters.Desktop{}, adapters.Journal{}))
}

func main() {}

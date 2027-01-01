//go:generate go run github.com/topsinoty/topsi-lib/go/cmd/bind
package main

import (
	"github.com/topsinoty/topsi-supervisor/adapters"
	"github.com/topsinoty/topsi-supervisor/core"
)

func init() {
	adapters.Export(core.New(adapters.Processes{}, adapters.Desktop{}, adapters.Journal{}))
}

func main() {}

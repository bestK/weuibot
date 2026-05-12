package main

import (
	"embed"

	"github.com/bestk/weuibot/backend/app"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app.Run(assets)
}
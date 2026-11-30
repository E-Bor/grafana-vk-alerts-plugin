package main

import (
	"os"

	"github.com/grafana/grafana-plugin-sdk-go/backend"

	"github.com/E-Bor/grafana-vk-alerts-plugin/pkg/plugin"
)

func main() {
	service := plugin.New()
	if err := backend.Manage("ebor-vkalerts-app", backend.ServeOpts{
		CallResourceHandler: service,
		CheckHealthHandler:  service,
	}); err != nil {
		backend.Logger.Error("VK Alerts stopped", "error", err)
		os.Exit(1)
	}
}

package main

import (
	"math/rand"
	"time"

	"mqtt-sim/chaos"
	"mqtt-sim/config"
	"mqtt-sim/device"
	"mqtt-sim/metrics"
)

func main() {

	rand.Seed(time.Now().UnixNano())

	cfg := config.Load()

    chaosEngine := chaos.New(cfg.Chaos)
    metrics := &metrics.Metrics{}
    metrics.StartPrinter()

	for i := 0; i < cfg.DeviceCount; i++ {

		d := device.New(i, cfg, chaosEngine, metrics)

		go d.Run()
	}

	select {}
}
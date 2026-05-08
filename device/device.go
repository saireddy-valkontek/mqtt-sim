package device

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"mqtt-sim/chaos"
	"mqtt-sim/config"
	mqttpkg "mqtt-sim/mqtt"
    "mqtt-sim/metrics"
) 

type Device struct {
    ID        string
    Interval  time.Duration
    Client mqtt.Client
    Topic  string
    Chaos *chaos.Engine
    Metrics *metrics.Metrics
}

func New(
	id int,
	cfg config.Config,
	chaosEngine *chaos.Engine,
	metrics *metrics.Metrics,
) *Device {

	deviceID := fmt.Sprintf("veh-%d", id)

	topic := fmt.Sprintf(
		cfg.MQTT.Topic,
		deviceID,
	)

	client := mqttpkg.NewClient(
		fmt.Sprintf("%s-%d", cfg.MQTT.ClientPrefix, id),
		cfg.MQTT,
		metrics,
	)

	return &Device{
		ID:       deviceID,
		Interval: cfg.SendInterval,
		Client:   client,
		Topic:    topic,
		Chaos:    chaosEngine,
		Metrics:  metrics,
	}
}

func (d *Device) GenerateTelemetry() map[string]interface{} {

	now := time.Now().Unix()

	engineOn := rand.Intn(100) > 30

	speed := 0
	rpm := 0
	state := "STOPPED"

	if engineOn {
		speed = rand.Intn(120)
		rpm = 700 + rand.Intn(3500)
		state = "RUNNING"
	}

	return map[string]interface{}{
		"ts":       now,
		"event_id": fmt.Sprintf("tel-%s-%d", d.ID, now),
		"msg":      "telemetry",
		"state":    state,
		"engine_on": engineOn,

		"vehicle": map[string]interface{}{
			"engine_status":            map[bool]string{true: "on", false: "off"}[engineOn],
			"rpm":                      rpm,
			"speed_kph":                speed,
			"speed_source":             "gps",
			"engine_load_pct":          rand.Intn(100),
			"throttle_pct":             rand.Intn(100),
			"coolant_temp_c":           70 + rand.Intn(30),
			"fuel_rate_lph":            rand.Float64() * 8,
			"fuel_src":                 "maf",
			"fuel_lph":                 rand.Float64() * 8,
			"kmpl":                     10 + rand.Float64()*15,
			"kmpl_ok":                  1,
			"maf_gps":                  rand.Float64() * 10,
			"fuel_rate_lph_est":        rand.Float64() * 8,
			"fuel_efficiency_kmpl_est": 10 + rand.Float64()*15,
			"fuel_efficiency_est_valid": 1,
			"fuel_level_pct":           rand.Intn(100),
			"intake_temp_c":            20 + rand.Intn(20),
			"engine_runtime_s":         rand.Intn(50000),
			"module_voltage_v":         12 + rand.Float64()*2,
			"mil_on":                   0,
			"dtc_count":                rand.Intn(3),
			"pending_dtc_count":        rand.Intn(2),

			"trip_active": map[bool]int{
				true:  1,
				false: 0,
			}[engineOn],

			"trip_seq":         rand.Intn(100),
			"trip_start_ts":    now - int64(rand.Intn(7200)),
			"trip_duration_s":  rand.Intn(7200),
			"trip_distance_km": rand.Float64() * 120,
			"trip_idle_s":      rand.Intn(600),
			"trip_fuel_used_l": rand.Float64() * 10,
			"trip_avg_kmpl":    10 + rand.Float64()*15,
			"trip_fuel_valid":  1,
			"trip_fuel_source": "maf_est",
		},

		"gps": map[string]interface{}{
			"fix":       true,
			"speed_kph": speed,
		},

		"power": map[string]interface{}{
			"battery_v": 12 + rand.Float64()*2,
			"battery_d": rand.Float64() * 5,
		},

		"network": map[string]interface{}{
			"signal": []string{
				"POOR",
				"FAIR",
				"GOOD",
				"EXCELLENT",
			}[rand.Intn(4)],
		},

		"fw": map[string]interface{}{
			"ver": "VT-1.0.3",
		},
	}
}

func (d *Device) Run() {

	startupDelay := time.Duration(rand.Intn(5000)) * time.Millisecond
	time.Sleep(startupDelay)

	for {

		jitter := time.Duration(rand.Intn(2000)-1000) * time.Millisecond

		sleepDuration := d.Interval + jitter

		if sleepDuration < time.Second {
			sleepDuration = time.Second
		}

		time.Sleep(sleepDuration)

		msg := d.GenerateTelemetry()

		payload, err := json.Marshal(msg)
		if err != nil {
			continue
		}

		// latency chaos
		if d.Chaos.ShouldDelay() {

			delay := time.Duration(rand.Intn(3000)) * time.Millisecond

            d.Metrics.IncLatencySpike()
			    // fmt.Println("latency spike:", d.ID, delay)

			time.Sleep(delay)
		}

		// disconnect chaos
		if d.Chaos.ShouldDisconnect() {
            d.Metrics.IncIntentionalDisconnect()
			// fmt.Println("disconnecting:", d.ID)

			d.Client.Disconnect(250)

			time.Sleep(5 * time.Second)

			token := d.Client.Connect()
			token.Wait()

			if token.Error() != nil {
                d.Metrics.IncFailed()
				fmt.Println("reconnect failed:", d.ID, token.Error())
			} else {
				d.Metrics.IncIntentionalReconnect()
				// fmt.Println("reconnected:", d.ID)
			}

			continue
		}

		// normal publish
		token := d.Client.Publish(
			d.Topic,
			0,
			false,
			payload,
		)

		token.Wait()

		if token.Error() != nil {
            d.Metrics.IncFailed()
            metrics.ClassifyError(token.Error())
			// fmt.Println("publish failed:", d.ID, token.Error())
			continue
		}

		d.Metrics.IncPublished()
		// fmt.Println("published:", d.ID)

		// burst chaos
		if d.Chaos.ShouldBurst() {

            d.Metrics.IncBurst()
			// fmt.Println("burst:", d.ID)

			for i := 0; i < d.Chaos.BurstCount(); i++ {

				burstToken := d.Client.Publish(
					d.Topic,
					0,
					false,
					payload,
				)

				burstToken.Wait()

				if burstToken.Error() != nil {
					d.Metrics.IncFailed()
					metrics.ClassifyError(burstToken.Error())
					// fmt.Println("burst publish failed:", d.ID, burstToken.Error())
				}
			}
		}
	}
}
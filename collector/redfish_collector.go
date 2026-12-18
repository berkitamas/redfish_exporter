package collector

import (
	"sync"
	"time"

	"github.com/apex/log"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stmcginnis/gofish"
	"github.com/stmcginnis/gofish/schemas"
)

// Metric name parts.
const (
	// Exporter namespace.
	namespace = "redfish"
	// Subsystem(s).
	exporter = "exporter"
	// Math constant for picoseconds to seconds.
	picoSeconds = 1e12
)

// Metric descriptors.
var (
	totalScrapeDurationDesc = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, exporter, "collector_duration_seconds"),
		"Collector time duration.",
		nil, nil,
	)
)

// RedfishCollector collects redfish metrics. It implements prometheus.Collector.
type RedfishCollector struct {
	redfishClient *gofish.APIClient
	collectors    map[string]prometheus.Collector
	redfishUp     prometheus.Gauge
}

// NewRedfishCollector return RedfishCollector
func NewRedfishCollector(host string, username string, password string, logger *log.Entry) *RedfishCollector {
	var collectors map[string]prometheus.Collector
	collectorLogCtx := logger
	redfishClient, err := newRedfishClient(host, username, password)
	if err != nil {
		collectorLogCtx.WithError(err).Error("error creating redfish client")
	} else {
		chassisCollector := NewChassisCollector(redfishClient, collectorLogCtx)
		systemCollector := NewSystemCollector(redfishClient, collectorLogCtx)
		managerCollector := NewManagerCollector(redfishClient, collectorLogCtx)

		collectors = map[string]prometheus.Collector{"chassis": chassisCollector, "system": systemCollector, "manager": managerCollector}
	}

	return &RedfishCollector{
		redfishClient: redfishClient,
		collectors:    collectors,
		redfishUp: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Subsystem: "",
				Name:      "up",
				Help:      "redfish up",
			},
		),
	}
}

// Describe implements prometheus.Collector.
func (r *RedfishCollector) Describe(ch chan<- *prometheus.Desc) {
	for _, collector := range r.collectors {
		collector.Describe(ch)
	}

}

// Collect implements prometheus.Collector.
func (r *RedfishCollector) Collect(ch chan<- prometheus.Metric) {

	scrapeTime := time.Now()
	if r.redfishClient != nil {
		defer r.redfishClient.Logout()
		r.redfishUp.Set(1)
		wg := &sync.WaitGroup{}
		wg.Add(len(r.collectors))

		for _, collector := range r.collectors {
			go func(collector prometheus.Collector) {
				defer wg.Done()
				collector.Collect(ch)
			}(collector)
		}
		wg.Wait()
	} else {
		r.redfishUp.Set(0)
	}

	ch <- r.redfishUp
	ch <- prometheus.MustNewConstMetric(totalScrapeDurationDesc, prometheus.GaugeValue, time.Since(scrapeTime).Seconds())
}

func newRedfishClient(host string, username string, password string) (*gofish.APIClient, error) {

	url := "https://" + host

	config := gofish.ClientConfig{
		Endpoint:              url,
		Username:              username,
		Password:              password,
		Insecure:              true,
		MaxConcurrentRequests: 15,
	}
	redfishClient, err := gofish.Connect(config)
	if err != nil {
		return nil, err
	}
	return redfishClient, nil
}

func parseCommonStatusHealth(status schemas.Health) (float64, bool) {
	switch status {
	case "OK":
		return 1, true
	case "Warning":
		return 2, true
	case "Critical":
		return 3, true
	default:
		return 0, false
	}
}

func parseCommonStatusState(status schemas.State) (float64, bool) {
	switch status {
	case "Enabled":
		return 1, true
	case "Disabled":
		return 2, true
	case "StandbyOffinline":
		return 3, true
	case "StandbySpare":
		return 4, true
	case "InTest":
		return 5, true
	case "Starting":
		return 6, true
	case "Absent":
		return 7, true
	case "UnavailableOffline":
		return 8, true
	case "Deferring":
		return 9, true
	case "Quiesced":
		return 10, true
	case "Updating":
		return 11, true
	default:
		return 0, false
	}
}

func parseCommonSeverityState(severity schemas.EventSeverity) (float64, bool) {
	switch severity {
	case "OK":
		return 1, true
	case "Warning":
		return 2, true
	case "Critical":
		return 3, true
	default:
		return 0, false
	}
}

func parseCommonPowerState(status schemas.PowerState) (float64, bool) {
	switch status {
	case "On":
		return 1, true
	case "Off":
		return 2, true
	case "PoweringOn":
		return 3, true
	case "PoweringOff":
		return 4, true
	default:
		return 0, false
	}
}

func parseLinkStatus(status schemas.LinkStatus) (float64, bool) {
	switch status {
	case "LinkUp":
		return 1, true
	case "NoLink":
		return 2, true
	case "LinkDown":
		return 3, true
	default:
		return 0, false
	}
}

func parsePortLinkStatus(status schemas.NetworkPortLinkStatus) (float64, bool) {
	if status == "Up" {
		return float64(1), true
	}
	return float64(0), false
}
func boolToFloat64(data bool) float64 {

	if data {
		return float64(1)
	}
	return float64(0)

}

func parsePhySecReArmMethod(method schemas.IntrusionSensorReArm) (float64, bool) {
	switch method {
	case "Manual":
		return 1, true
	case "Automatic":
		return 2, true
	default:
		return 0, false
	}
}

func parsePhySecIntrusionSensor(method schemas.IntrusionSensor) (float64, bool) {
	switch method {
	case "Normal":
		return 1, true
	case "TamperingDetected":
		return 2, true
	case "HardwareIntrusion":
		return 3, true
	default:
		return 0, false
	}
}

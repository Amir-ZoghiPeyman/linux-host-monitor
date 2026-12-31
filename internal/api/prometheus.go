package api

import (
	"fmt"
	"log"
	"net/http"
	"strings"
)

func PrometheusMetricsHandler(w http.ResponseWriter, r *http.Request) {
	NewPrometheusMetricsHandler(defaultCollector)(w, r)
}

// NewPrometheusMetricsHandler returns an HTTP handler emitting Prometheus text metrics using c.
func NewPrometheusMetricsHandler(c Collector) http.HandlerFunc {
	collector := c.withDefaults()
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		host, err := collector.Host()
		if err != nil {
			http.Error(w, "failed to collect host metrics", http.StatusInternalServerError)
			return
		}
		cpu, err := collector.CPU()
		if err != nil {
			http.Error(w, "failed to collect cpu metrics", http.StatusInternalServerError)
			return
		}
		mem, err := collector.Memory()
		if err != nil {
			http.Error(w, "failed to collect memory metrics", http.StatusInternalServerError)
			return
		}
		disk, err := collector.Disk("/")
		if err != nil {
			http.Error(w, "failed to collect disk metrics", http.StatusInternalServerError)
			return
		}
		units := collector.Systemd(systemdUnitsFromEnv())
		netStats, netErr := collector.Network()
		diskStats, diskErr := collector.DiskIO()

		var b strings.Builder

		fmt.Fprintf(&b, "# HELP host_uptime_seconds System uptime in seconds.\n")
		fmt.Fprintf(&b, "# TYPE host_uptime_seconds gauge\n")
		fmt.Fprintf(&b, "host_uptime_seconds{hostname=%q} %.2f\n\n", host.Hostname, host.UptimeSeconds)

		fmt.Fprintf(&b, "# HELP host_cpu_cores Number of logical CPU cores.\n")
		fmt.Fprintf(&b, "# TYPE host_cpu_cores gauge\n")
		fmt.Fprintf(&b, "host_cpu_cores %d\n\n", cpu.Cores)

		fmt.Fprintf(&b, "# HELP host_cpu_load_average System load average.\n")
		fmt.Fprintf(&b, "# TYPE host_cpu_load_average gauge\n")
		fmt.Fprintf(&b, "host_cpu_load_average{interval=\"1m\"} %.2f\n", cpu.Load1)
		fmt.Fprintf(&b, "host_cpu_load_average{interval=\"5m\"} %.2f\n", cpu.Load5)
		fmt.Fprintf(&b, "host_cpu_load_average{interval=\"15m\"} %.2f\n\n", cpu.Load15)

		fmt.Fprintf(&b, "# HELP host_memory_bytes Memory usage in bytes.\n")
		fmt.Fprintf(&b, "# TYPE host_memory_bytes gauge\n")
		fmt.Fprintf(&b, "host_memory_bytes{type=\"total\"} %d\n", mem.TotalBytes)
		fmt.Fprintf(&b, "host_memory_bytes{type=\"available\"} %d\n", mem.AvailableBytes)
		fmt.Fprintf(&b, "host_memory_bytes{type=\"used\"} %d\n\n", mem.UsedBytes)

		fmt.Fprintf(&b, "# HELP host_disk_bytes Disk usage in bytes.\n")
		fmt.Fprintf(&b, "# TYPE host_disk_bytes gauge\n")
		fmt.Fprintf(&b, "host_disk_bytes{mount=%q,type=\"total\"} %d\n", disk.MountPath, disk.TotalBytes)
		fmt.Fprintf(&b, "host_disk_bytes{mount=%q,type=\"available\"} %d\n", disk.MountPath, disk.AvailableBytes)
		fmt.Fprintf(&b, "host_disk_bytes{mount=%q,type=\"used\"} %d\n\n", disk.MountPath, disk.UsedBytes)

		fmt.Fprintf(&b, "# HELP host_systemd_unit_active Systemd unit active state (1=active, 0=inactive).\n")
		fmt.Fprintf(&b, "# TYPE host_systemd_unit_active gauge\n")
		for _, u := range units {
			fmt.Fprintf(&b, "host_systemd_unit_active{unit=%q} %d\n", u.Unit, u.Value)
		}

		if netErr == nil && len(netStats) > 0 {
			fmt.Fprintf(&b, "\n# HELP host_net_receive_bytes_total Total bytes received per network interface.\n")
			fmt.Fprintf(&b, "# TYPE host_net_receive_bytes_total counter\n")
			for _, iface := range netStats {
				if iface.Device == "lo" {
					continue
				}
				fmt.Fprintf(&b, "host_net_receive_bytes_total{device=%q} %d\n", iface.Device, iface.ReceiveBytes)
			}

			fmt.Fprintf(&b, "\n# HELP host_net_transmit_bytes_total Total bytes transmitted per network interface.\n")
			fmt.Fprintf(&b, "# TYPE host_net_transmit_bytes_total counter\n")
			for _, iface := range netStats {
				if iface.Device == "lo" {
					continue
				}
				fmt.Fprintf(&b, "host_net_transmit_bytes_total{device=%q} %d\n", iface.Device, iface.TransmitBytes)
			}

			fmt.Fprintf(&b, "\n# HELP host_net_receive_drops_total Total receive packet drops per network interface.\n")
			fmt.Fprintf(&b, "# TYPE host_net_receive_drops_total counter\n")
			for _, iface := range netStats {
				if iface.Device == "lo" {
					continue
				}
				fmt.Fprintf(&b, "host_net_receive_drops_total{device=%q} %d\n", iface.Device, iface.ReceiveDrops)
			}

			fmt.Fprintf(&b, "\n# HELP host_net_transmit_drops_total Total transmit packet drops per network interface.\n")
			fmt.Fprintf(&b, "# TYPE host_net_transmit_drops_total counter\n")
			for _, iface := range netStats {
				if iface.Device == "lo" {
					continue
				}
				fmt.Fprintf(&b, "host_net_transmit_drops_total{device=%q} %d\n", iface.Device, iface.TransmitDrops)
			}
		}

		if diskErr == nil && len(diskStats) > 0 {
			fmt.Fprintf(&b, "\n# HELP host_disk_read_bytes_total Total bytes read per block device.\n")
			fmt.Fprintf(&b, "# TYPE host_disk_read_bytes_total counter\n")
			for _, d := range diskStats {
				fmt.Fprintf(&b, "host_disk_read_bytes_total{device=%q} %d\n", d.Device, d.ReadBytes)
			}

			fmt.Fprintf(&b, "\n# HELP host_disk_write_bytes_total Total bytes written per block device.\n")
			fmt.Fprintf(&b, "# TYPE host_disk_write_bytes_total counter\n")
			for _, d := range diskStats {
				fmt.Fprintf(&b, "host_disk_write_bytes_total{device=%q} %d\n", d.Device, d.WriteBytes)
			}

			fmt.Fprintf(&b, "\n# HELP host_disk_io_time_seconds_total Total time spent doing I/O in seconds.\n")
			fmt.Fprintf(&b, "# TYPE host_disk_io_time_seconds_total counter\n")
			for _, d := range diskStats {
				fmt.Fprintf(&b, "host_disk_io_time_seconds_total{device=%q} %.3f\n", d.Device, float64(d.IOTimeMillis)/1000.0)
			}
		}

		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(b.String())); err != nil {
			log.Printf("write prometheus response: %v", err)
		}
	}
}

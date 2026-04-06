package maintenance

import (
	"context"
	"testing"
	"time"

	"github.com/grafana/grafana/pkg/models"
	. "github.com/smartystreets/goconvey/convey"
)

func TestMaintenanceBoundaryMatching(t *testing.T) {
	Convey("MaintenanceService Endpoint Matching", t, func() {
		s := &MaintenanceService{}
		ctx := context.Background()
		now := time.Now().Unix()

		s.activeCache = []*models.Maintenance{
			{
				OrgId:          1,
				StartTime:      now - 60,
				EndTime:        now + 60,
				Name:           "IP Maintenance",
				EndpointType:   "ServerIP",
				Endpoints:      "192.168.1.18",
				AlertsImpacted: "*",
			},
			{
				OrgId:          1,
				StartTime:      now - 60,
				EndTime:        now + 60,
				Name:           "Hostname Maintenance",
				EndpointType:   "DeviceName",
				Endpoints:      "web-01",
				AlertsImpacted: "*",
			},
		}

		Convey("Should match exact IP", func() {
			isMaintained := s.IsMaintained(ctx, 1, 999, "192.168.1.18")
			So(isMaintained, ShouldBeTrue)
		})

		Convey("Should NOT match partial IP (e.g. 192.168.1.185)", func() {
			isMaintained := s.IsMaintained(ctx, 1, 999, "192.168.1.185")
			So(isMaintained, ShouldBeFalse)
		})

		Convey("Should match IP with boundary characters", func() {
			// e.g. metric name "os_cpu{host=192.168.1.18}" or similar where IP is distinct
			isMaintained := s.IsMaintained(ctx, 1, 999, "192.168.1.18:9100") // Port separator
			So(isMaintained, ShouldBeTrue)

			isMaintained = s.IsMaintained(ctx, 1, 999, "host-192.168.1.18-metrics") // Hyphen separators
			So(isMaintained, ShouldBeTrue)
		})

		Convey("Should match exact Hostname", func() {
			isMaintained := s.IsMaintained(ctx, 1, 999, "web-01")
			So(isMaintained, ShouldBeTrue)
		})

		Convey("Should NOT match partial Hostname", func() {
			isMaintained := s.IsMaintained(ctx, 1, 999, "web-011")
			So(isMaintained, ShouldBeFalse)
		})
	})
}

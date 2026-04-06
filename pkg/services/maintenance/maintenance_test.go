package maintenance

import (
	"context"
	"testing"
	"time"

	"github.com/grafana/grafana/pkg/models"
	. "github.com/smartystreets/goconvey/convey"
)

func TestMaintenanceService(t *testing.T) {
	Convey("MaintenanceService IsMaintained", t, func() {
		s := &MaintenanceService{}
		ctx := context.Background()
		now := time.Now().Unix()

		s.activeCache = []*models.Maintenance{
			{
				OrgId:          1,
				StartTime:      now - 60,
				EndTime:        now + 60,
				Name:           "Active General",
				EndpointType:   "ServerIP",
				Endpoints:      "192.168.1.1, 10.0.0.1",
				AlertsImpacted: "*",
			},
			{
				OrgId:          1,
				StartTime:      now - 60,
				EndTime:        now + 60,
				Name:           "Active Specific Alert",
				EndpointType:   "DeviceName",
				Endpoints:      "db-01",
				AlertsImpacted: "10, 20, 30",
			},
			{
				OrgId:          1,
				StartTime:      now + 3600, // Future
				EndTime:        now + 7200,
				Name:           "Future",
				EndpointType:   "ServerIP",
				Endpoints:      "192.168.1.2",
				AlertsImpacted: "*",
			},
			{
				OrgId:          2, // Different Org
				StartTime:      now - 60,
				EndTime:        now + 60,
				Name:           "Org 2",
				EndpointType:   "ServerIP",
				Endpoints:      "192.168.1.1",
				AlertsImpacted: "*",
			},
		}

		Convey("Should return true for active maintenance with * alerts", func() {
			isMaintained := s.IsMaintained(ctx, 1, 999, "192.168.1.1")
			So(isMaintained, ShouldBeTrue)
		})

		Convey("Should return true for active maintenance with specific alerts (matched)", func() {
			isMaintained := s.IsMaintained(ctx, 1, 20, "db-01")
			So(isMaintained, ShouldBeTrue)
		})

		Convey("Should return false for active maintenance with specific alerts (not matched)", func() {
			isMaintained := s.IsMaintained(ctx, 1, 99, "db-01")
			So(isMaintained, ShouldBeFalse)
		})

		Convey("Should return false for future maintenance", func() {
			isMaintained := s.IsMaintained(ctx, 1, 999, "192.168.1.2")
			So(isMaintained, ShouldBeFalse)
		})

		Convey("Should return false if OrgId mismatch (checking against Org 2 record only)", func() {
			s.activeCache = append(s.activeCache, &models.Maintenance{
				OrgId:     2,
				StartTime: now - 60, EndTime: now + 60, Endpoints: "10.0.0.99", AlertsImpacted: "*", EndpointType: "ServerIP",
			})

			isMaintained := s.IsMaintained(ctx, 1, 999, "10.0.0.99")
			So(isMaintained, ShouldBeFalse)
		})
	})
}

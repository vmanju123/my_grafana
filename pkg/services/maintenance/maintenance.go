package maintenance

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/grafana/grafana/pkg/bus"
	"github.com/grafana/grafana/pkg/infra/log"
	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/registry"
)

func init() {
	registry.RegisterService(&MaintenanceService{})
}

type MaintenanceService struct {
	log           log.Logger
	activeCache   []*models.Maintenance
	cacheLock     sync.RWMutex
	Bus           bus.Bus `inject:""`
	refreshTicker *time.Ticker
	paramsUpdated chan bool
}

var service *MaintenanceService

func GetService() (*MaintenanceService, bool) {
	if service == nil {
		return nil, false
	}
	return service, true
}

func (s *MaintenanceService) Init() error {
	s.log = log.New("maintenance-service")
	s.activeCache = make([]*models.Maintenance, 0)
	s.paramsUpdated = make(chan bool)
	service = s

	// Refresh cache periodically to ensure active maintenance windows are loaded.
	s.refreshTicker = time.NewTicker(time.Hour * 1)

	go s.runRefresher()
	return nil
}

func (s *MaintenanceService) runRefresher() {
	s.refreshCache()
	s.cleanupOldMaintenance()

	cleanupTicker := time.NewTicker(time.Hour * 24)

	for {
		select {
		case <-s.refreshTicker.C:
			s.refreshCache()
		case <-cleanupTicker.C:
			s.cleanupOldMaintenance()
		case <-s.paramsUpdated:
			s.refreshCache()
		}
	}
}

func (s *MaintenanceService) cleanupOldMaintenance() {
	oneWeekAgo := time.Now().AddDate(0, 0, -7).Unix()
	cmd := &models.DeleteOldMaintenanceCommand{Timestamp: oneWeekAgo}
	if err := s.Bus.Dispatch(cmd); err != nil {
		s.log.Error("Failed to clean up old maintenance records", "error", err)
	} else {
		s.log.Debug("Cleaned up old maintenance records")
	}
}

func (s *MaintenanceService) refreshCache() {
	s.log.Debug("Refreshing maintenance cache")

	// Fetch active and upcoming maintenance windows
	queryAll := &models.GetUpcomingMaintenanceQuery{
		OrgId: 0, // 0 for all
		Limit: 1000,
	}

	if err := s.Bus.Dispatch(queryAll); err != nil {
		s.log.Error("Failed to refresh maintenance cache", "error", err)
		return
	}

	s.cacheLock.Lock()
	defer s.cacheLock.Unlock()

	// Filter relevant maintenance windows (active now or starting within next hour)
	now := time.Now().Unix()
	oneHour := now + 3600

	filtered := make([]*models.Maintenance, 0)
	for _, m := range queryAll.Result {
		// Relevant if: StartTime < (Now + 1h) AND EndTime > Now
		if m.StartTime < oneHour && m.EndTime > now {
			filtered = append(filtered, m)
		}
	}

	s.activeCache = filtered
	s.log.Debug("Maintenance cache refreshed", "count", len(s.activeCache))
}

func (s *MaintenanceService) IsMaintained(ctx context.Context, orgId int64, alertId int64, endpoint string) bool {
	s.cacheLock.RLock()
	defer s.cacheLock.RUnlock()

	if len(s.activeCache) == 0 {
		return false
	}

	now := time.Now().Unix()

	for _, m := range s.activeCache {
		if m.OrgId != orgId {
			continue
		}

		// Skip "Custom Query" type — handled at ES query level
		if m.EndpointType == "Custom Query" {
			continue
		}

		// Check Time
		if now < m.StartTime || now > m.EndTime {
			continue
		}

		// Check Alerts Impacted
		// If *, all alerts. If not *, check if ID is in list.
		if m.AlertsImpacted != "*" && m.AlertsImpacted != "" {
			ids := strings.Split(m.AlertsImpacted, ",")
			found := false
			for _, idStr := range ids {
				// Trim and check
				if strings.TrimSpace(idStr) == fmt.Sprintf("%d", alertId) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		// Check Endpoint
		if s.matchEndpoint(m, endpoint) {
			return true
		}
	}
	return false
}

func (s *MaintenanceService) matchEndpoint(m *models.Maintenance, endpoint string) bool {
	targets := strings.Split(m.Endpoints, ",")
	for _, t := range targets {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}

		// Escape the target string to treat it as a literal
		escapedTarget := regexp.QuoteMeta(t)
		// Use word boundaries to match the whole word
		regexPattern := fmt.Sprintf(`\b%s\b`, escapedTarget)

		matched, err := regexp.MatchString(regexPattern, endpoint)
		if err != nil {
			s.log.Error("Invalid regex pattern for maintenance endpoint", "pattern", regexPattern, "error", err)
			continue
		}

		if matched {
			return true
		}
	}

	return false
}

// Signal to update cache immediately
func (s *MaintenanceService) UpdateParams() {
	go func() { s.paramsUpdated <- true }()
}

// GetActiveCustomQueries returns a list of custom query strings from active maintenance
// windows of type "Custom Query" for the given org and alert.
// These are injected as must_not clauses in the Elasticsearch query.
func (s *MaintenanceService) GetActiveCustomQueries(orgId int64, alertId int64) []string {
	s.cacheLock.RLock()
	defer s.cacheLock.RUnlock()

	if len(s.activeCache) == 0 {
		return nil
	}

	now := time.Now().Unix()
	var queries []string

	for _, m := range s.activeCache {
		// Only "Custom Query" type uses ES-level suppression
		if m.EndpointType != "Custom Query" {
			continue
		}

		// Filter by org if specified
		if orgId != 0 && m.OrgId != orgId {
			continue
		}

		// Only active right now
		if now < m.StartTime || now > m.EndTime {
			continue
		}

		// Check AlertsImpacted: match "*" always, or match specific alert ID
		if m.AlertsImpacted == "*" {
			// Applies to all alerts — always include
		} else if alertId != 0 && m.AlertsImpacted != "" {
			ids := strings.Split(m.AlertsImpacted, ",")
			found := false
			for _, idStr := range ids {
				if strings.TrimSpace(idStr) == fmt.Sprintf("%d", alertId) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		} else {
			continue
		}

		// For custom queries, the Endpoints field contains the ES query string
		q := strings.TrimSpace(m.Endpoints)
		if q != "" {
			queries = append(queries, q)
		}
	}

	return queries
}

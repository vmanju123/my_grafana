package models

import (
	"errors"
	"time"
)

var (
	ErrMaintenanceNotFound = errors.New("Maintenance Not Found")
)

type Maintenance struct {
	Id                int64     `json:"id"`
	OrgId             int64     `json:"orgId"`
	Name              string    `json:"name"`
	StartTime         int64     `json:"startTime"` // Unix Timestamp
	EndTime           int64     `json:"endTime"`   // Unix Timestamp
	Endpoints         string    `json:"endpoints"` // Comma separated or JSON
	EndpointType      string    `json:"endpointType"`
	AlertsImpacted    string    `json:"alertsImpacted"`
	Team              string    `json:"team"`
	ResolvedEndpoints string    `json:"resolvedEndpoints"`
	Created           time.Time `json:"created"`
	Updated           time.Time `json:"updated"`
}

type AddMaintenanceCommand struct {
	OrgId             int64  `json:"orgId"`
	Name              string `json:"name" binding:"Required"`
	StartTime         int64  `json:"startTime" binding:"Required"`
	EndTime           int64  `json:"endTime" binding:"Required"`
	Endpoints         string `json:"endpoints" binding:"Required"`
	EndpointType      string `json:"endpointType" binding:"Required"`
	AlertsImpacted    string `json:"alertsImpacted"`
	Team              string `json:"team"`
	ResolvedEndpoints string `json:"resolvedEndpoints"`

	Result *Maintenance
}

type UpdateMaintenanceCommand struct {
	Id                int64  `json:"id" binding:"Required"`
	OrgId             int64  `json:"orgId"`
	Name              string `json:"name"`
	StartTime         int64  `json:"startTime"`
	EndTime           int64  `json:"endTime"`
	Endpoints         string `json:"endpoints"`
	EndpointType      string `json:"endpointType"`
	AlertsImpacted    string `json:"alertsImpacted"`
	Team              string `json:"team"`
	ResolvedEndpoints string `json:"resolvedEndpoints"`

	Result *Maintenance
}

type DeleteMaintenanceCommand struct {
	Id    int64 `json:"id" binding:"Required"`
	OrgId int64 `json:"orgId"`
}

type DeleteOldMaintenanceCommand struct {
	Timestamp int64
}

type GetMaintenanceQuery struct {
	Id    int64 `json:"id"`
	OrgId int64 `json:"orgId"`

	Result *Maintenance
}

type GetActiveMaintenanceQuery struct {
	OrgId     int64 `json:"orgId"`
	Timestamp int64 `json:"timestamp"` // Check if active at this time

	Result []*Maintenance
}

type GetUpcomingMaintenanceQuery struct {
	OrgId int64 `json:"orgId"`
	Limit int   `json:"limit"`

	Result []*Maintenance
}

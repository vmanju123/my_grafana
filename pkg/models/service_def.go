package models

type ServiceDefinitions struct {
	Id        string   `json:"id"`
	Seq       int64    `json:"seq"`
	Service   string   `json:"service"`
	Community string   `json:"community"`
	Geolat    float64  `json:"geolat"`
	Geolon    float64  `json:"geolon"`
	Pattern   string   `json:"pattern"`
	Subnets   []string `json:"subnets"`
	TeamId    int64    `json:"teamId"`
	Context   string   `json:"context"`
}

type ServiceDefPg struct {
	Id        string  `json:"id"`
	Seq       int64   `json:"seq"`
	Service   string  `json:"service"`
	Community string  `json:"community"`
	Geolat    float64 `json:"geolat"`
	Geolon    float64 `json:"geolon"`
	Pattern   string  `json:"pattern"`
	Subnets   string  `json:"subnets"`
	TeamId    int64   `json:"teamId"`
	Context   string  `json:"context"`
}

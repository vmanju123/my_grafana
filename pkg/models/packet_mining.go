package models

type SensorMachineDetails struct {
	Class          string   `json:"_class"`
	MachineUuid    string   `json:"machineUuid"`
	SensorName     string   `json:"sensorName"`
	SensorId       int64    `json:"sensorId"`
	MachineIps     []string `json:"machineIps"`
	Model          string   `json:"model"`
	Os             string   `json:"os"`
	MonitorAdapter string   `json:"monitorAdapter"`
	SwVersion      string   `json:"swVersion"`
	TotalMemory    int64    `json:"totalMemory"`
	TotalCpu       int64    `json:"totalCpu"`
}

type SensorInterfaceDetails struct {
	Class          string `json:"_class"`
	Id             string `json:"id"`
	SensorId       int64  `json:"sensorId"`
	SensorType     int64  `json:"sensorType"`
	InterfaceId    int64  `json:"interfaceId"`
	InterfaceName  string `json:"interfaceName"`
	InterfaceSpeed int64  `json:"interfaceSpeed"`
}

type InterfaceDetails struct {
	InterfaceId   int64  `json:"interfaceId"`
	InterfaceName string `json:"interfaceName"`
}

type PacketDetails struct {
	SensorId   string              `json:"sensorId"`   // MachineUuid from SensorMachineDetails
	SensorName string              `json:"sensorName"` // SensorName from SensorMachineDetails
	InfDetails []*InterfaceDetails `json:"interfaceDetails"`
	StartTime  int64               `json:"startTime"`
	Duration   int64               `json:"duration"`
}

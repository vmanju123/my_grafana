package api

import (
	"fmt"
	"io"
	"net/http"

	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/services/packet_mining"
	"github.com/grafana/grafana/pkg/setting"
)

func GetAllSensorDetails(c *models.ReqContext) Response {
	res, err := packet_mining.NewPacketDetails(GetReportDataSource()).GetallSensorDetails()
	if err != nil {
		fmt.Println(1, err)
	}
	return JSON(200, res)
}

func GetPcapFile(c *models.ReqContext, w http.ResponseWriter, r *http.Request) Response {
	resp := packet_mining.NewPacketDetails(GetReportDataSource()).GetPcapFile(r.URL.RawQuery, setting.PlatformUrl)
	if resp != nil {
		w.Header().Set("Content-Disposition", "attachment; filename="+c.Params("sensorName")+".pcap")
		defer resp.Body.Close()
		io.Copy(w, resp.Body)
		return Respond(200, "")
	}
	return Empty(500)
}

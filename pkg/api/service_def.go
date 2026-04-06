package api

import (
	"fmt"
	"io"
	"os"

	"github.com/gocarina/gocsv"
	"github.com/grafana/grafana/pkg/models"
	servicedef "github.com/grafana/grafana/pkg/services/servicedef"
	"github.com/grafana/grafana/pkg/setting"
	"github.com/grafana/grafana/pkg/util"
)

func CreateNewServiceDef(c *models.ReqContext, srvDef models.ServiceDefinitions) Response {
	if setting.ServiceDefinition {
		res, err := servicedef.NewServiceDef(GetReportDataSource()).AddNewServiceDef(srvDef)
		if err != nil {
			fmt.Println(1, err)
			return JSON(500, res)
		}
		if res == "Service Definitions limit Exceeded" {
			return JSON(403, util.DynMap{"msg": res})
		}
		return JSON(200, util.DynMap{"id": res})
	}
	return Respond(405, "Service Definitions Disabled")
}

func GetAllServiceDefinitions(c *models.ReqContext) Response {
	if setting.ServiceDefinition {
		res, err := servicedef.NewServiceDef(GetReportDataSource()).GetallServiceDefs()
		if err != nil {
			fmt.Println(1, err)
		}
		return JSON(200, res)
	}
	return Respond(405, "Service Definitions Disabled")
}

func GetServiceDefById(c *models.ReqContext) Response {
	if setting.ServiceDefinition {
		res, err := servicedef.NewServiceDef(GetReportDataSource()).GetServiceDef(c.Params(":id"))
		if err != nil {
			fmt.Println(1, err)
			return JSON(404, nil)
		}
		return JSON(200, res)
	}
	return Respond(405, "Service Definitions Disabled")
}

func UpdateServiceDefById(c *models.ReqContext, srvDef models.ServiceDefinitions) Response {
	if setting.ServiceDefinition {
		res, err := servicedef.NewServiceDef(GetReportDataSource()).UpdateServiceDef(srvDef, c.Params(":id"))
		if err != nil {
			fmt.Println(1, err)
			return JSON(404, nil)
		}
		return JSON(200, res)
	}
	return Respond(405, "Service Definitions Disabled")
}

func DeleteServiceDefById(c *models.ReqContext) Response {
	if setting.ServiceDefinition {
		_, err := servicedef.NewServiceDef(GetReportDataSource()).DeleteServiceDef(c.Params(":id"))
		if err != nil {
			return JSON(403, nil)
		}
		return JSON(200, nil)
	}
	return Respond(405, "Service Definitions Disabled")
}

func ImportServiceDef(c *models.ReqContext) Response {
	// 32MB
	err := c.Req.ParseMultipartForm(32 << 20) // Specify the maximum size for the form data
	if err != nil {
		return Respond(400, err)
	}

	file, _, err := c.Req.FormFile("file")
	if err != nil {
		return Respond(400, err)
	}
	defer file.Close()

	tempFile, err := os.CreateTemp("", "temp-*.csv")
	if err != nil {
		return Respond(400, "Error")
	}
	defer os.Remove(tempFile.Name())

	_, err = io.Copy(tempFile, file)
	if err != nil {
		return Respond(400, "Error0")
	}
	_, err = tempFile.Seek(0, 0)
	if err != nil {
		return Respond(400, "Error1")
	}

	var csvConfig []models.ServiceDefPg
	err1 := gocsv.UnmarshalFile(tempFile, &csvConfig)
	if err1 != nil {
		return Respond(400, err1.Error())
	}
	// fmt.Println("csvConfig", csvConfig)
	resp, err1 := servicedef.NewServiceDef(GetReportDataSource()).ImportServiceDefs(csvConfig)
	if err1 != nil {
		return Respond(500, resp)
	}
	// if res == "Service Definitions limit Exceeded" {
	// 	return JSON(403, util.DynMap{"msg": res})
	// }
	return Respond(200, true)
}

package api

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"

	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/util"
)

func ncmDiffDownload(c *models.ReqContext, w http.ResponseWriter, r *http.Request) Response {
	fmt.Println("starting ncm cfgbkup diff")
	deviceIp := c.Query("deviceIp")
	group := c.Query("group")
	ver1 := c.Query("ver1")
	ver2 := c.Query("ver2")

	//fmt.Println("deviceIp", deviceIp)
	//fmt.Println("group", group)
	//fmt.Println("ver1", ver1)
	//fmt.Println("ver2", ver2)

	app := "python3"
	script := "/thoughtdata/platform/td_ncm/td_cfgbkup_diff.py"
	cmd := exec.Command(app, script, deviceIp, group, ver1, ver2)
	stdout, err := cmd.Output()
	if err != nil {
		fmt.Println("unable to execute td_cfgbkup_diff", err.Error())
		fmt.Println("td_cfgbkup_diff: ", string(stdout))
		return Respond(500, util.DynMap{
			"message": "Unable to get response",
		})
	}
	fmt.Println("td_cfgbkup_diff: ", string(stdout))

	http.ServeFile(w, r, "/var/lib/grafana/td-ncm-cdiff/cfg_diff_raw.html")
	fmt.Println("serving cfg_diff_raw.html")
	return Respond(200, nil)
}

func ncmCfgDownload(c *models.ReqContext, w http.ResponseWriter, r *http.Request) Response {
	fmt.Println("starting ncm cfgbkup fetch")
	deviceIp := c.Query("deviceIp")
	group := c.Query("group")
	ver1 := c.Query("ver1")

	cfgFile := fmt.Sprintf("/thoughtdata/platform/td_ncm/data/%s/%s/%s/result.log", deviceIp, group, ver1)
	_, err := os.Stat(cfgFile)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("unable to execute ncmCfgDownload: file not exist ", err.Error())
		} else {
			fmt.Println("unable to execute ncmCfgDownload:", err.Error())
		}
		return Respond(500, util.DynMap{
			"message": "Unable to get response",
		})
	}

	http.ServeFile(w, r, cfgFile)
	fmt.Println("serving ", cfgFile)
	return Respond(200, nil)
}

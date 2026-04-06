package api

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/services/manageDashboard"
	"github.com/grafana/grafana/pkg/setting"
	"github.com/grafana/grafana/pkg/util"
)

func MoveFolder(c *models.ReqContext, req models.FolderRequest) Response {
	// basePath := filepath.Join(provisioning.DashboardProvisioningPath, "td-dashboards")
	basePath := setting.DashboardProvisioningPath + "/td-dashboards"
	var errorsPresent bool = false
	for _, folder := range req.Folders {
		err := CheckAndCreateDir(basePath, folder.Items.Title)
		fmt.Println(err)
		dstPath := filepath.Join(basePath, folder.Items.Title)
		src := filepath.Join(setting.DashboardProvisioningPath, "dashboards", folder.Items.Title)
		errors := MoveCheckedFiles(folder.Items.Items, src, dstPath)
		if errorsPresent != true && errors != false {
			errorsPresent = true
		}
	}

	res := "Dashboards provisioned successfully. "
	if errorsPresent {
		res += "However, some dashboards were not able to be provisioned. Please check the logs for more details."
	}
	return JSON(200, util.DynMap{
		"message": fmt.Sprintf(res),
	})
	// return Respond(200, req)
}

func CopyFile(src, dst string) error {
	inFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer inFile.Close()

	outFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, inFile)
	if err != nil {
		return err
	}

	err = outFile.Sync()
	if err != nil {
		return err
	}

	return nil
}

func MoveCheckedFiles(items []models.Item, src, destinationPath string) (errors bool) {
	for _, item := range items {
		if item.Checked {
			srcPath := filepath.Join(src, item.Title)
			dstPath := filepath.Join(destinationPath, item.Title)
			if err := CopyFile(srcPath, dstPath); err != nil {
				fmt.Printf("Failed to provision %s: %v\n", item.Title, err)
				return true
			} else {
				// fmt.Printf("Successfully provisioned %s\n", item.Title )
			}
		}
	}
	return
}

func CheckAndCreateDir(basePath, dirName string) error {
	fullPath := filepath.Join(basePath, dirName)
	// Check if the directory exists
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		// Directory does not exist, create it
		err := os.MkdirAll(fullPath, 0755)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			if os.IsPermission(err) {
				fmt.Println("Permission denied. Check the directory permissions.")
			} else {
				fmt.Println("Other error occurred.")
			}
			// return
		}
	} else if err != nil {
		// Other error (not related to the directory not existing)
		return fmt.Errorf("failed to check directory: %w", err)
	} else {
	}
	return nil
}

func GetBaseDashboards() Response {
	subdirs := manageDashboard.ReadDashboardsInFolder()
	return JSON(200, subdirs)
}

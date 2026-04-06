package manageDashboard

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/grafana/grafana/pkg/setting"
)

type Item struct {
	UID      string `json:"uid"`
	Title    string `json:"title"`
	ID       string `json:"id"`
	FolderID string `json:"folderId"`
}

type Subdirectory struct {
	Title string `json:"title"`
	Items []Item `json:"items"`
	ID    string `json:"id"`
}

func ReadDashboardsInFolder() (subdirs []Subdirectory) {
	baseDir := setting.DashboardProvisioningPath + "/dashboards"
	subdirs, err := readDirectory(baseDir)
	if err != nil {
		fmt.Println("Error reading directory:", err)
		return
	}

	return subdirs
}

func readDirectory(baseDir string) ([]Subdirectory, error) {
	var subdirectories []Subdirectory

	err := filepath.WalkDir(baseDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if path == baseDir {
				return nil // Skip the base directory itself
			}

			// Process each subdirectory
			subdirectory := Subdirectory{
				Title: d.Name(),
				ID:    uuid.NewString(),
			}

			files, err := os.ReadDir(path)
			if err != nil {
				return err
			}

			for _, file := range files {
				if !file.IsDir() {
					item := Item{
						UID:      generateUID(file.Name()),
						Title:    file.Name(),
						ID:       uuid.NewString(),
						FolderID: subdirectory.ID,
					}
					subdirectory.Items = append(subdirectory.Items, item)
				}
			}

			subdirectories = append(subdirectories, subdirectory)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return subdirectories, nil
}

// generateUID creates a unique identifier based on the file name
func generateUID(fileName string) string {
	return fmt.Sprintf("%s_%s", fileName, uuid.NewString()[:8])
}

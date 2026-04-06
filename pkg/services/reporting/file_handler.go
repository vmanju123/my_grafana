package reporting

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

type ReportKeeper struct {
	FileId       string
	ReportId     string
	FileName     string
	FileSize     string
	FileLocation string
	Status       string
	Timestamp    int64
	// FileType     string
	// Duration          string
	// Notice            string
	// HasData           bool
	// HasRenderedPanels bool
	// MailStatus        bool
	// ErrorDetails      string
}

// type zipEntry struct {
// 	name     string
// 	data     []byte
// 	offset   uint32
// 	crc32    uint32
// 	compData []byte
// }

func setup_report_file(id, report_name, dashboard_name, dataPath, filetype, file_format string, isadhoc bool) (fileNameStr, dirloc string, err error) {

	timeNow := time.Now()
	// fileId := uuid.New().String()

	if isadhoc {
		dirloc = dataPath + "/reportDocs/adhoc/tmp/" + id + "/"
	} else {
		dirloc = dataPath + "/reportDocs/scheduled/tmp/" + id + "/"
	}

	err = os.MkdirAll(dirloc, 0777)
	if err != nil {
		fmt.Println(3, "Reporting error: report_process, unable to create report files folder", err.Error())
		// r.log.Error("Reporting error: report_process, unable to create report files folder", id, err)
		return
	}
	timeStr := timeNow.Format("20060102_150405_-0700")
	fileNameStr = report_name + "_" + dashboard_name + "_" + timeStr + file_format

	// // if !download || reportData.ReportType == "schedule" {
	// rk = ReportKeeper{
	// 	FileId:       fileId,
	// 	ReportId:     id,
	// 	FileName:     fileNameStr,
	// 	FileLocation: dirloc,
	// 	FileType:     filetype,
	// }
	// // if !isadhoc {
	// // 	// path.Join(rk.FileLocation, rk.FileName)
	// // addFileDetailsToKeeper(rk)
	// // }
	return
}

// func addFileDetailsToKeeperTable(rk []ReportKeeper) {
// 	addFileDetailsToKeeperSlice(rk)
// }

// func update_report_file_keeper(rkeeper ReportKeeper, hasData, hasRenderedPanels, mailStatus bool, timeNow time.Time) {
// 	filename := path.Join(rkeeper.FileLocation, rkeeper.FileName)

// 	fileStat, err := os.Stat(filename)
// 	if err != nil {
// 		if !hasData && !hasRenderedPanels {
// 			updateFileDetailsOnError("", "No Data", rkeeper.FileId, timeNow.Unix())
// 		} else {
// 			updateFileDetailsOnError("", "Failed", rkeeper.FileId, timeNow.Unix())
// 		}
// 	} else {
// 		if !mailStatus {
// 			if !hasData && !hasRenderedPanels {
// 				updateFileDetails(getSize(fileStat.Size()), "No Data", rkeeper.FileId, timeNow.Unix())
// 			} else {
// 				updateFileDetails(getSize(fileStat.Size()), "Failed", rkeeper.FileId, timeNow.Unix())
// 			}
// 		} else {
// 			updateFileDetails(getSize(fileStat.Size()), "Success", rkeeper.FileId, timeNow.Unix())
// 		}
// 	}
// }

// func update_report_file_keepers(rk []ReportKeeper, hasData, hasRenderedPanels, mailStatus bool, timeNow time.Time) {
// 	for _, rkeeper := range rk {
// 		update_report_file_keeper(rkeeper, hasData, hasRenderedPanels, mailStatus, timeNow)
// 	}
// }

func createZip(outputPath string, files []string) error {
	if len(files) == 0 {
		return fmt.Errorf("no files provided to zip")
	}
	// fmt.Println("createZip files", files)
	// os.Create(output)

	// zipFile, err := os.OpenFile(outputPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0777)
	zipFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("unable to create zip file: %w", err)
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	baseDir := filepath.Dir(files[0])

	for _, filePath := range files {
		if filePath == "" {
			continue
		}

		file, err := os.Open(filePath)
		if err != nil {
			fmt.Println("Skipping file due to open error", filePath, err)
			continue
		}

		info, err := file.Stat()
		if err != nil {
			file.Close()
			fmt.Println("Skipping file due to stat error: ", filePath, err)
			continue
		}

		header, err := zip.FileInfoHeader(info)
		if err != nil {
			file.Close()
			fmt.Println("Skipping file due to header error: ", filePath, err)
			continue
		}

		relPath, err := filepath.Rel(baseDir, filePath)
		if err != nil {
			file.Close()
			fmt.Println("Skipping file due to relative path error: ", filePath, err)
			continue
		}
		header.Name = relPath
		header.Method = zip.Deflate

		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			file.Close()
			fmt.Println("Skipping file due to zip writer error: ", filePath, err)
			continue
		}

		_, err = io.Copy(writer, file)
		file.Close() // Close after copying
		if err != nil {
			fmt.Println("Failed to copy file: ", filePath, err)
			continue
		}
	}

	return nil
}

func removeFiles(files []string) (err error) {
	for _, f := range files {
		err = os.Remove(f)
		if err != nil {
			fmt.Println("Failed to remove file: ", f, err)
		}
	}
	return
}

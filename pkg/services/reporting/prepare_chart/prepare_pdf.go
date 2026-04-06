package preparechart

import (
	"context"
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
	"github.com/go-echarts/go-echarts/v2/types"
	"github.com/grafana/grafana/pkg/infra/log"
	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/services/rendering"
	"github.com/jung-kurt/gofpdf"

	// "github.com/grafana/grafana/pkg/services/reporting"
	"github.com/grafana/grafana/pkg/setting"
)

type RenderPdf struct {
	// imageDirs  []string
	panelImages   []*panelImage
	dataLoc       string
	PdfName       string
	log           log.Logger
	adhoc         bool
	dashboardName string
	from          string
	to            string
	duration      string
	logopath      string
}

type panelImage struct {
	imageDir         string
	panelType        string
	panelName        string
	panelDescription string
}

func NewRenderPdf(imageDirs []*panelImage, pdfFilename, reportName, dashboardName, logopath string, adhoc bool) *RenderPdf {
	locArr := strings.Split(pdfFilename, "/")
	dataLoc := strings.Join(locArr[:len(locArr)-1], "/")
	return &RenderPdf{imageDirs, dataLoc, pdfFilename, log.New("report: renderPdf"), adhoc, dashboardName, "", "", "", logopath}
}

func (ren *RenderPdf) SetTime(from, to, duration string) {
	ren.from = from
	ren.to = to
	ren.duration = duration
}

func getDurationTitle(duration, schedule string) string {
	if schedule == "Week" {
		schedule = "Day"
	} else if schedule == "Day" {
		schedule = "Hour"
	} else if schedule == "Hourly" {
		schedule = "Minute"
	} else if schedule == "Daily" {
		schedule = "Hour"
	} else if schedule == "Weekly" {
		schedule = "Day"
	} else if schedule == "Monthly" {
		// todo: schduled custom duration
		schedule = "Month"
	}
	durationInt, _ := strconv.Atoi(duration)
	if durationInt > 1 {
		return duration + " " + schedule + "s"
	} else {
		return duration + " " + schedule
	}
}

type PageOptions struct {
	Iheight, Iwidth                                                                     float64 // imageHeight, imageWidth
	Pheight, Pwidth                                                                     float64 // pageHeight
	RecW, RecH, RecH2                                                                   float64 // rectangle
	LogoX, LogoY, LogoW, LogoH                                                          float64 // td-logo
	FontSize1                                                                           float64
	CTableWidthL, CTableWidthR, CTableLeftAlign, CTableHeight                           float64 // configTable
	DashDescSetX, Fontsize2, DashDescHeight                                             float64 // dashboardDescription
	PContainerSize                                                                      float64
	PTwidth, PTheight, PTSetX                                                           float64 // panelTitle width, height
	PDwidth, PDheight, PDfontSize, PDSetX                                               float64 // panelDescription width, height, fontsize
	PTableCell1, PTableCell2, PTableCell3, PTableLeftAlign, PTableHeight                float64 //panelTable
	ImageAlignSetY                                                                      float64
	ImageSetX                                                                           float64
	RenderErrorSetX                                                                     float64
	LineBreak1, LineBreak2, LineBreak3, LineBreak4, LineBreak5, LineBreak6, LineBreakN1 float64
}

// 640x360 imageSize, 297x210 A4Pagesize
// 960×540 imageSize, 297x210 A4Pagesize
// 1024×576 imageSize, 346x252 pageSize
// 1280x720 imageSize, 346x252 pageSize
// 1600x900 imageSize, 346x252 pageSize
// 1920x1080 imageSize, 480x349 pageSize
// 2048x1152 imageSize, 480x349 pageSize
func NewPageOptions(resolution string) *PageOptions {
	switch resolution {
	case "640x360":
		return &PageOptions{
			Iheight:         0, // 250,
			Iwidth:          0, // 100,
			Pheight:         297,
			Pwidth:          210,
			RecH:            270,
			RecW:            200,
			RecH2:           275,
			LogoX:           11,
			LogoY:           18,
			LogoW:           65,
			LogoH:           0,
			FontSize1:       9,
			Fontsize2:       11,
			CTableWidthL:    30,
			CTableWidthR:    80,
			CTableLeftAlign: 85, //(210 - wSum + 70) / 2
			CTableHeight:    6,
			DashDescSetX:    10,
			DashDescHeight:  5,
			// linebreak1 7
			PContainerSize: 52,
			PTwidth:        0,
			PTheight:       7,
			PTSetX:         10,
			PDwidth:        0,
			PDheight:       5,
			PDSetX:         10,
			// PDfontSize: 9,
			PTableCell1:     60,
			PTableCell2:     60,
			PTableCell3:     60,
			PTableLeftAlign: 15, //(210 - wSum) / 2
			PTableHeight:    6,
			ImageAlignSetY:  -15,
			ImageSetX:       20,
			RenderErrorSetX: 10,
			LineBreak1:      6,
			LineBreak2:      1,
			LineBreak3:      7,
			LineBreak4:      96,
			LineBreak5:      10,
			LineBreakN1:     -1,
		}
	case "960x540":
		return &PageOptions{
			Iheight:         100, // 100,
			Iwidth:          190, // 190,
			Pheight:         297, // 297
			Pwidth:          210, // 210
			RecH:            270,
			RecW:            200,
			RecH2:           275,
			LogoX:           11,
			LogoY:           18,
			LogoW:           65,
			LogoH:           0,
			FontSize1:       9,
			Fontsize2:       11,
			CTableWidthL:    30,
			CTableWidthR:    80,
			CTableLeftAlign: 85, //(210 - wSum + 70) / 2
			CTableHeight:    6,
			DashDescSetX:    10,
			DashDescHeight:  5,
			// linebreak1 7
			PContainerSize: 52,
			PTwidth:        0,
			PTheight:       7,
			PTSetX:         10,
			PDwidth:        0,
			PDheight:       5,
			PDSetX:         10,
			// PDfontSize: 9,
			PTableCell1:     60,
			PTableCell2:     60,
			PTableCell3:     60,
			PTableLeftAlign: 15, //(210 - wSum) / 2
			PTableHeight:    6,
			ImageAlignSetY:  -15,
			ImageSetX:       10,
			RenderErrorSetX: 10,
			LineBreak1:      6,
			LineBreak2:      1,
			LineBreak3:      5,
			LineBreak4:      96,
			LineBreak5:      10,
			LineBreakN1:     -1,
		}
	case "1024x576":
		// fmt.Println("1024x576")
		return &PageOptions{
			Iheight:         120, // 120,
			Iwidth:          230, // 230,
			Pheight:         346, // 346
			Pwidth:          252, // 252
			RecH:            336, // 336
			RecW:            242, // 242
			RecH2:           326,
			LogoX:           36,
			LogoY:           20,
			LogoW:           65,
			LogoH:           0,
			FontSize1:       9,
			Fontsize2:       11,
			CTableWidthL:    30,
			CTableWidthR:    80,
			CTableLeftAlign: 130, //130 //(210 - wSum + 70) / 2
			CTableHeight:    6,
			DashDescSetX:    10,
			DashDescHeight:  5,
			// linebreak1 7
			PContainerSize: 78,
			PTwidth:        0,
			PTheight:       7,
			PTSetX:         12,
			PDwidth:        0,
			PDheight:       5,
			PDSetX:         10,
			// PDfontSize: 9,
			PTableCell1:     60,
			PTableCell2:     60,
			PTableCell3:     60,
			PTableLeftAlign: 38, //33 //(210 - wSum) / 2
			PTableHeight:    6,
			ImageAlignSetY:  -15,
			ImageSetX:       10,
			RenderErrorSetX: 10,
			LineBreak1:      6,
			LineBreak2:      1,
			LineBreak3:      7,
			LineBreak4:      96,
			LineBreak5:      10,
			LineBreak6:      25,
			LineBreakN1:     -1,
		}
	case "1280x720":
		// fmt.Println("1280x720")
		return &PageOptions{
			Iheight:         120, // 120,
			Iwidth:          230, // 230,
			Pheight:         346, // 346
			Pwidth:          252, // 252
			RecH:            336, // 336
			RecW:            242, // 242
			RecH2:           326,
			LogoX:           36,
			LogoY:           20,
			LogoW:           65,
			LogoH:           0,
			FontSize1:       9,
			Fontsize2:       11,
			CTableWidthL:    30,
			CTableWidthR:    80,
			CTableLeftAlign: 130, //130 //(210 - wSum + 70) / 2
			CTableHeight:    6,
			DashDescSetX:    10,
			DashDescHeight:  5,
			// linebreak1 7
			PContainerSize: 78,
			PTwidth:        0,
			PTheight:       7,
			PTSetX:         12,
			PDwidth:        0,
			PDheight:       5,
			PDSetX:         10,
			// PDfontSize: 9,
			PTableCell1:     60,
			PTableCell2:     60,
			PTableCell3:     60,
			PTableLeftAlign: 38, //33 //(210 - wSum) / 2
			PTableHeight:    6,
			ImageAlignSetY:  -15,
			ImageSetX:       10,
			RenderErrorSetX: 10,
			LineBreak1:      6,
			LineBreak2:      1,
			LineBreak3:      7,
			LineBreak4:      96,
			LineBreak5:      10,
			LineBreak6:      25,
			LineBreakN1:     -1,
		}
	case "1600x900":
		// fmt.Println("1600x900")
		return &PageOptions{
			Iheight:         120, // 120,
			Iwidth:          230, // 230,
			Pheight:         346, // 346
			Pwidth:          252, // 252
			RecH:            336, // 336
			RecW:            242, // 242
			RecH2:           326,
			LogoX:           36,
			LogoY:           20,
			LogoW:           65,
			LogoH:           0,
			FontSize1:       9,
			Fontsize2:       11,
			CTableWidthL:    30,
			CTableWidthR:    80,
			CTableLeftAlign: 130, //130 //(210 - wSum + 70) / 2
			CTableHeight:    6,
			DashDescSetX:    10,
			DashDescHeight:  5,
			// linebreak1 7
			PContainerSize: 78,
			PTwidth:        0,
			PTheight:       7,
			PTSetX:         12,
			PDwidth:        0,
			PDheight:       5,
			PDSetX:         10,
			// PDfontSize: 9,
			PTableCell1:     60,
			PTableCell2:     60,
			PTableCell3:     60,
			PTableLeftAlign: 38, //33 //(210 - wSum) / 2
			PTableHeight:    6,
			ImageAlignSetY:  -15,
			ImageSetX:       10,
			RenderErrorSetX: 10,
			LineBreak1:      6,
			LineBreak2:      1,
			LineBreak3:      7,
			LineBreak4:      96,
			LineBreak5:      10,
			LineBreak6:      25,
			LineBreakN1:     -1,
		}
	case "1920x1080":
		// fmt.Println("1920x1080")
		return &PageOptions{
			Iheight:         180, // 180,
			Iwidth:          325, // 325,
			Pheight:         480, // 480
			Pwidth:          349, // 349
			RecH:            460, // 460
			RecW:            338, // 338
			RecH2:           460,
			LogoX:           50,
			LogoY:           22,
			LogoW:           70,
			LogoH:           0,
			FontSize1:       10,
			Fontsize2:       12,
			CTableWidthL:    36,
			CTableWidthR:    85,
			CTableLeftAlign: 170, //130 //(210 - wSum + 70) / 2
			CTableHeight:    7,
			DashDescSetX:    10,
			DashDescHeight:  5,
			// linebreak1 7
			PContainerSize: 160,
			PTwidth:        0,
			PTheight:       8,
			PTSetX:         12,
			PDwidth:        0,
			PDheight:       5,
			PDSetX:         10,
			// PDfontSize: 9,
			PTableCell1:     70,
			PTableCell2:     70,
			PTableCell3:     70,
			PTableLeftAlign: 62, //33 //(210 - wSum) / 2
			PTableHeight:    8,
			ImageAlignSetY:  -15,
			ImageSetX:       10,
			RenderErrorSetX: 10,
			LineBreak1:      6,
			LineBreak2:      1,
			LineBreak3:      7,
			LineBreak4:      96,
			LineBreak5:      10,
			LineBreak6:      90,
			LineBreakN1:     -1,
		}
	case "2048x1152":
		// fmt.Println("1920x1080")
		return &PageOptions{
			Iheight:         180, // 180
			Iwidth:          325, // 325
			Pheight:         480, // 480
			Pwidth:          349, // 349
			RecH:            460, // 460
			RecW:            338, // 338
			RecH2:           460,
			LogoX:           50,
			LogoY:           22,
			LogoW:           70,
			LogoH:           0,
			FontSize1:       10,
			Fontsize2:       12,
			CTableWidthL:    36,
			CTableWidthR:    85,
			CTableLeftAlign: 170, //130 //(210 - wSum + 70) / 2
			CTableHeight:    7,
			DashDescSetX:    10,
			DashDescHeight:  5,
			// linebreak1 7
			PContainerSize: 160,
			PTwidth:        0,
			PTheight:       8,
			PTSetX:         12,
			PDwidth:        0,
			PDheight:       5,
			PDSetX:         10,
			// PDfontSize: 9,
			PTableCell1:     70,
			PTableCell2:     70,
			PTableCell3:     70,
			PTableLeftAlign: 62, //33 //(210 - wSum) / 2
			PTableHeight:    8,
			ImageAlignSetY:  -15,
			ImageSetX:       10,
			RenderErrorSetX: 10,
			LineBreak1:      6,
			LineBreak2:      1,
			LineBreak3:      7,
			LineBreak4:      96,
			LineBreak5:      10,
			LineBreak6:      90,
			LineBreakN1:     -1,
		}
	}
	return nil
}

func (ren *RenderPdf) PreparePDF(rec *models.ReportElasticConfig, pOptions *PageOptions) (filename string, err error) {
	var opt gofpdf.ImageOptions
	if rec.Rconfig.Range {
		rec.Rconfig.Duration = ren.duration
	} else {
		rec.Rconfig.Duration = getDurationTitle(rec.Rconfig.Duration, rec.Rconfig.Schedule)
	}

	// new pdf
	pdf := gofpdf.New("P", "mm", "A4", "") // 210 x 297
	// fmt.Println("pdf", pdf)
	pdf.SetFont("Arial", "", pOptions.FontSize1) // 720/24 // fontsize1
	// pdf.AddPage()

	pdf.AddPageFormat("P", gofpdf.SizeType{Wd: pOptions.Pwidth, Ht: pOptions.Pheight}) // pHeight, pWidth

	// rectangle border
	// pdf.Rect(5, 5, 200, 270, "D")
	pdf.Rect(5, 5, pOptions.RecW, pOptions.RecH, "D") // recW, recH

	// logo image
	if _, err := os.Stat(ren.logopath); !os.IsNotExist(err) {
		opt.ImageType = "png"
		pdf.ImageOptions(ren.logopath, pOptions.LogoX, pOptions.LogoY, pOptions.LogoW, pOptions.LogoH, false, opt, 0, "") // logoX, logoY, logoW, logoH
	}

	// table for dashboard details
	fancyTable := func() {
		w := []float64{pOptions.CTableWidthL, pOptions.CTableWidthR} // configTableWidthL, configTableWidthR
		wSum := 0.0
		for _, v := range w {
			wSum += v
		}
		left := pOptions.CTableLeftAlign // (210 - wSum + 70) / 2 // configTableLeftAlign
		// left := (210 - wSum + 70) / 2 // (210 - wSum + 70) / 2 // configTableLeftAlign
		// fmt.Println("left", left)
		pdf.SetX(left)
		pdf.SetFillColor(224, 235, 255)
		pdf.SetFont("", "", 0)

		// 	Data
		fill := false
		vars := []string{"Email Id", "Report Name", "Dashboard Name", "ReportType", "Timezone", "From Time", "To Time", "Duration", "Filter"}
		values := []string{rec.EmailID, rec.ReportName, rec.DashboardName, rec.ReportType, rec.Rconfig.TimeZone, ren.from, ren.to, rec.Rconfig.Duration, rec.RendFilter}
		for i := range values {
			pdf.SetX(left)
			border := ""
			if i == len(values)-1 {
				border = "RTLB"
			} else {
				border = "RTL"
			}
			pdf.CellFormat(w[0], pOptions.CTableHeight, vars[i], border, 0, "", fill, 0, "")   //CTableHeight
			pdf.CellFormat(w[1], pOptions.CTableHeight, values[i], border, 0, "", fill, 0, "") //CTableHeight
			pdf.Ln(-1)
			fill = !fill
		}
		pdf.SetX(left)
	}
	// pdf.SetFont("Arial", "", 9)
	fancyTable()
	pdf.Ln(pOptions.LineBreak1) // LineBreak1

	// dashboard description design
	dashboardDescription := func(description string) {
		pdf.SetX(pOptions.DashDescSetX)                                        //DashDescSetX
		pdf.SetFont("Arial", "", 11)                                           // fontsize2
		pdf.MultiCell(0, pOptions.DashDescHeight, description, "", "C", false) // DashDescHeight
		pdf.Ln(pOptions.LineBreak2)                                            //linebreak2
	}
	if rec.DashboardDescription != "" {
		dashboardDescription(rec.DashboardDescription)
	}
	pdf.Ln(pOptions.LineBreak3) //linebreak3

	// PanelName Title design
	PanelTitle := func(titleStr string) {
		pdf.SetX(pOptions.PTSetX)                    //PTSetX
		pdf.SetFont("Arial", "", pOptions.Fontsize2) // fontsize2
		pdf.SetFillColor(255, 194, 153)
		pdf.CellFormat(pOptions.PTwidth, pOptions.PTheight, titleStr, "", 1, "C", true, 0, "") //pTwidth, pTheight
		pdf.Ln(pOptions.LineBreak2)                                                            //linebreak2
	}
	// PanelTitle("PanelName")

	PanelTitleStat := func(titleStr string, x, y, ptWidth, ptHeight float64, ln int) {
		pdf.SetXY(x, y)                              //PTSetX
		pdf.SetFont("Arial", "", pOptions.Fontsize2) // fontsize2
		pdf.SetFillColor(255, 194, 153)
		pdf.CellFormat(ptWidth, ptHeight, titleStr, "", ln, "C", true, 0, "") //pTwidth, pTheight
		pdf.Ln(pOptions.LineBreak2)                                           //linebreak2
	}

	// panelDescription design
	panelDescription := func(description string) {
		pdf.SetX(10)
		pdf.SetFont("Arial", "", pOptions.FontSize1)                                   // FontSize1 or PDfontSize
		pdf.MultiCell(pOptions.PDwidth, pOptions.PDheight, description, "", "", false) // pDwidth, pDheight
		pdf.Ln(pOptions.LineBreak2)                                                    //linebreak2
	}
	// panelDescription("some text")

	// table for panel
	fancyPanelTable := func() {
		// pdf.SetY(pdf.GetY() + 5)
		pdf.SetFont("Arial", "", pOptions.FontSize1)                                     // fontsize1
		w := []float64{pOptions.PTableCell1, pOptions.PTableCell2, pOptions.PTableCell3} // pTableCell1, pTableCell2, pTableCell3
		// wSum := 0.0
		// for _, v := range w {
		// 	wSum += v
		// }
		left := pOptions.PTableLeftAlign // (210 - wSum) / 2 // PTableLeftAlign
		// fmt.Println(left)
		pdf.SetX(left) // pTableLeftAlign
		pdf.SetFillColor(224, 235, 255)
		pdf.SetFont("", "", 0)
		// 	Data
		fill := true
		from := []string{"Start Time", ren.from}
		to := []string{"End Time", ren.to}
		duration := []string{"Duration", rec.Rconfig.Duration}
		for i := range from {
			pdf.SetX(left)
			border := "RTLB"
			pdf.CellFormat(w[0], pOptions.PTableHeight, from[i], border, 0, "", fill, 0, "")     // panelTableHeight
			pdf.CellFormat(w[1], pOptions.PTableHeight, to[i], border, 0, "", fill, 0, "")       // panelTableHeight
			pdf.CellFormat(w[2], pOptions.PTableHeight, duration[i], border, 0, "", fill, 0, "") // panelTableHeight
			pdf.Ln(pOptions.LineBreakN1)                                                         // //LineBreakN1
			fill = !fill
		}
		pdf.SetX(left)
	}
	// fancyPanelTable()
	// pdf.Ln(40)

	halfPageCounter := 0
	prevStat := false
	// adding panels
	for i := 0; i < len(ren.panelImages); i++ {
		if i > len(ren.panelImages)-1 && len(ren.panelImages) != 1 {
			continue
		}

		if ren.panelImages[i].panelDescription != "" {
			if ren.panelImages[i].panelDescription[0] == 34 && ren.panelImages[i].panelDescription[len(ren.panelImages[i].panelDescription)-1] == 34 {
				ren.panelImages[i].panelDescription = ren.panelImages[i].panelDescription[1 : len(ren.panelImages[i].panelDescription)-1]
			}
		}
		// fmt.Println()
		// fmt.Println("pdf getY panel Begin", pdf.GetY(), ren.panelImages[i].panelName, len(ren.panelImages[i].panelDescription))
		if halfPageCounter == 1 || halfPageCounter%2 != 0 {
			pdf.AddPageFormat("P", gofpdf.SizeType{Wd: pOptions.Pwidth, Ht: pOptions.Pheight}) // pHeight, pWidth
			pdf.Rect(5, 5, pOptions.RecW, pOptions.RecH2, "D")                                 // recW, recH2
			pdf.SetFooterFunc(func() {
				pdf.SetY(pOptions.ImageAlignSetY)             // imageAlignSetY
				pdf.SetFont("Arial", "I", pOptions.FontSize1) // fontsize1
				pdf.CellFormat(0, 10, fmt.Sprintf("Page %d/{nb}", pdf.PageNo()),
					"", 0, "C", false, 0, "")
			})
		} else if halfPageCounter != 0 {
			// fmt.Println("ren.panelImages[i].panelName", ren.panelImages[i].panelName, i%2 == 0, prevStat)
			// fmt.Println("halfPageCounter", halfPageCounter, i)
			if i%2 == 0 || halfPageCounter%2 == 0 {
				pdf.Ln(pOptions.LineBreak6)
			}
			if prevStat {
				prevStat = !prevStat
				if len(ren.panelImages[i].panelDescription) > 256 {
					// pdf.AddPage()                                      // addpage
					pdf.AddPageFormat("P", gofpdf.SizeType{Wd: pOptions.Pwidth, Ht: pOptions.Pheight}) // pHeight, pWidth
					pdf.Rect(5, 5, pOptions.RecW, pOptions.RecH2, "D")                                 // recW, recH2
					pdf.SetFooterFunc(func() {
						pdf.SetY(pOptions.ImageAlignSetY)             // imageAlignSetY
						pdf.SetFont("Arial", "I", pOptions.FontSize1) // fontsize1
						pdf.CellFormat(0, 10, fmt.Sprintf("Page %d/{nb}", pdf.PageNo()),
							"", 0, "C", false, 0, "")
					})
				} else {
					if pOptions.Iheight == 0 || pOptions.Iheight == 100 || pOptions.Iheight == 120 {
						pdf.SetY(pOptions.PContainerSize)
					}
					pdf.Ln(pOptions.LineBreak4) //linebreak4
				}
			} else {
				if pdf.GetY() > pOptions.PContainerSize || len(ren.panelImages[i].panelDescription) > 256 {
					// pdf.AddPage()                                      // addpage
					pdf.AddPageFormat("P", gofpdf.SizeType{Wd: pOptions.Pwidth, Ht: pOptions.Pheight}) // pHeight, pWidth
					pdf.Rect(5, 5, pOptions.RecW, pOptions.RecH2, "D")                                 // recW, recH2
					pdf.SetFooterFunc(func() {
						pdf.SetY(pOptions.ImageAlignSetY)             // imageAlignSetY
						pdf.SetFont("Arial", "I", pOptions.FontSize1) // fontsize1
						pdf.CellFormat(0, 10, fmt.Sprintf("Page %d/{nb}", pdf.PageNo()),
							"", 0, "C", false, 0, "")
					})
				} else {
					pdf.Ln(pOptions.LineBreak4) //linebreak4
				}
			}
		} else if halfPageCounter == 0 {
			// fmt.Println("pdf getY 3", pdf.GetY())

			// footer pagenumber
			pdf.SetFooterFunc(func() {
				pdf.SetY(pOptions.ImageAlignSetY)             // imageAlignSetY
				pdf.SetFont("Arial", "I", pOptions.FontSize1) // fontsize1
				pdf.CellFormat(0, 10, fmt.Sprintf("Page %d/{nb}", pdf.PageNo()),
					"", 0, "C", false, 0, "")
			})
		}
		// pdf.Ln(40)
		// pdf.AddPage()
		if ren.panelImages[i].panelType != "stat" {
			PanelTitle(ren.panelImages[i].panelName)
			if ren.panelImages[i].panelDescription != "" {
				// fmt.Println(ren.panelImages[i].panelDescription)
				panelDescription(ren.panelImages[i].panelDescription)
			}
			fancyPanelTable()
		}

		// pdf.SetFont("Arial", "", 11)
		pdf.SetX(pOptions.ImageSetX) //afterPanelSetX

		if _, err := os.Stat(ren.panelImages[i].imageDir); !os.IsNotExist(err) {
			opt.ImageType = "png"
			// fmt.Println(ren.panelImages[i].panelType, prevStat)
			if ren.panelImages[i].panelType == "stat" {
				prevStat = true
				statPanelsCount := getCountOfStatPanels(i, ren.panelImages)
				if statPanelsCount == 1 {
					PanelTitle(ren.panelImages[i].panelName)
				}
				fancyPanelTable()
				if pOptions.Iheight == 0 {
					for j := 0; j < statPanelsCount; j++ {
						if statPanelsCount == 1 {
							pOptions.Iwidth = 110
							pOptions.Iheight = 63
							pdf.SetXY(pdf.GetX()+35, pdf.GetY()+5)
						} else {
							pOptions.Iwidth = 75
							pOptions.Iheight = 43
							if j == 0 {
								// pdf.SetXY(15, pdf.GetY())
								PanelTitleStat(ren.panelImages[i+j].panelName, 27, pdf.GetY()+5, 75, 7, 2)
								pdf.SetX(pdf.GetX() + 17)

							} else if j == 1 {
								// pdf.SetXY(pdf.GetX()+120, pdf.GetY())
								PanelTitleStat(ren.panelImages[i+j].panelName, pdf.GetX()+80, pdf.GetY()-8, 75, 7, 2)
								pdf.SetXY(pdf.GetX()+97, pdf.GetY())
							} else if j == 2 {
								// pdf.SetXY(pdf.GetX()-120, pdf.GetY()+65)
								PanelTitleStat(ren.panelImages[i+j].panelName, pdf.GetX()-80, pdf.GetY()+50, 75, 7, 2)
								pdf.SetX(pdf.GetX() + 17)
							} else if j == 3 {
								// pdf.SetXY(pdf.GetX()+120, pdf.GetY())
								PanelTitleStat(ren.panelImages[i+j].panelName, pdf.GetX()+80, pdf.GetY()-8, 75, 7, 2)
								pdf.SetX(pdf.GetX() + 97)
							}
						}
						pdf.ImageOptions(ren.panelImages[i+j].imageDir, pdf.GetX(), pdf.GetY(), pOptions.Iwidth, pOptions.Iheight, false, opt, 0, "") //iHeight, iWidth
					}
					pOptions.Iheight = 0
					pOptions.Iwidth = 0
				} else if pOptions.Iheight == 100 {
					for j := 0; j < statPanelsCount; j++ {
						if statPanelsCount == 1 {
							pOptions.Iwidth = 110
							pOptions.Iheight = 63
							pdf.SetXY(pdf.GetX()+35, pdf.GetY()+5)
						} else {
							pOptions.Iwidth = 75
							pOptions.Iheight = 43
							if j == 0 {
								PanelTitleStat(ren.panelImages[i+j].panelName, 27, pdf.GetY()+5, 75, 7, 2)
								pdf.SetX(pdf.GetX() + 17)
							} else if j == 1 {
								PanelTitleStat(ren.panelImages[i+j].panelName, pdf.GetX()+80, pdf.GetY()-8, 75, 7, 2)
								pdf.SetXY(pdf.GetX()+97, pdf.GetY())
							} else if j == 2 {
								PanelTitleStat(ren.panelImages[i+j].panelName, pdf.GetX()-80, pdf.GetY()+50, 75, 7, 2)
								pdf.SetX(pdf.GetX() + 17)
							} else if j == 3 {
								PanelTitleStat(ren.panelImages[i+j].panelName, pdf.GetX()+80, pdf.GetY()-8, 75, 7, 2)
								pdf.SetX(pdf.GetX() + 97)
							}
						}
						pdf.ImageOptions(ren.panelImages[i+j].imageDir, pdf.GetX(), pdf.GetY(), pOptions.Iwidth, pOptions.Iheight, false, opt, 0, "") //iHeight, iWidth
					}
					pOptions.Iheight = 100
					pOptions.Iwidth = 190
				} else if pOptions.Iheight == 120 {
					for j := 0; j < statPanelsCount; j++ {
						if statPanelsCount == 1 {
							pOptions.Iwidth = 110
							pOptions.Iheight = 63
							pdf.SetXY(pdf.GetX()+35, pdf.GetY()+5)
						} else {
							if j == 0 {
								pOptions.Iwidth = 101
								pOptions.Iheight = 58
								// pdf.Ln(0)
								// pdf.SetXY(15, pdf.GetY())
								PanelTitleStat(ren.panelImages[i+j].panelName, 15, pdf.GetY()+5, 101, 7, 2)
								pdf.SetX(pdf.GetX() + 5)

							} else if j == 1 {
								pOptions.Iwidth = 101
								pOptions.Iheight = 58
								// pdf.SetXY(pdf.GetX()+120, pdf.GetY())

								PanelTitleStat(ren.panelImages[i+j].panelName, pdf.GetX()+115, pdf.GetY()-8, 101, 7, 2)
								pdf.SetXY(pdf.GetX()+120, pdf.GetY())
							} else if j == 2 {
								pOptions.Iwidth = 101
								pOptions.Iheight = 58
								// pdf.SetXY(pdf.GetX()-120, pdf.GetY()+65)

								PanelTitleStat(ren.panelImages[i+j].panelName, pdf.GetX()-115, pdf.GetY()+65, 101, 7, 2)
								pdf.SetX(pdf.GetX() + 5)
							} else if j == 3 {
								pOptions.Iwidth = 101
								pOptions.Iheight = 58
								// pdf.SetXY(pdf.GetX()+120, pdf.GetY())

								PanelTitleStat(ren.panelImages[i+j].panelName, pdf.GetX()+115, pdf.GetY()-8, 101, 7, 2)
								pdf.SetX(pdf.GetX() + 120)
							}
						}
						pdf.ImageOptions(ren.panelImages[i+j].imageDir, pdf.GetX(), pdf.GetY(), pOptions.Iwidth, pOptions.Iheight, false, opt, 0, "") //iHeight, iWidth
					}
					pOptions.Iheight = 120
					pOptions.Iwidth = 230
				} else if pOptions.Iheight == 180 {
					for j := 0; j < statPanelsCount; j++ {
						if statPanelsCount == 1 {
							pOptions.Iwidth = 190
							pOptions.Iheight = 109
							// pdf.SetXY(pdf.GetX()+60, pdf.GetY()+8)
							pdf.SetXY(pdf.GetX()+5, pdf.GetY()+8)
						} else if statPanelsCount == 2 {
							if j == 0 {
								pOptions.Iwidth = 150
								pOptions.Iheight = 86
								PanelTitleStat(ren.panelImages[i+j].panelName, pdf.GetX()-47, pdf.GetY()+5, 150, 7, 2)
								pdf.SetXY(pdf.GetX(), pdf.GetY())
							} else if j == 1 {
								pOptions.Iwidth = 150
								pOptions.Iheight = 86
								PanelTitleStat(ren.panelImages[i+j].panelName, pdf.GetX()-174, pdf.GetY()-8, 150, 7, 2)
								pdf.SetXY(pdf.GetX()+170, pdf.GetY())
							}
						} else if statPanelsCount >= 3 {
							if j == 0 {
								pOptions.Iwidth = 95
								pOptions.Iheight = 54
								// pdf.SetXY(pdf.GetX(), pdf.GetY())

								PanelTitleStat(ren.panelImages[i+j].panelName, pdf.GetX()-47, pdf.GetY()+5, 95, 7, 2)
							} else if j == 1 || j == 4 {
								pOptions.Iwidth = 95
								pOptions.Iheight = 54
								// pdf.SetXY(pdf.GetX()+110, pdf.GetY())

								PanelTitleStat(ren.panelImages[i+j].panelName, pdf.GetX()+115, pdf.GetY()-8, 95, 7, 1)
								pdf.SetXY(pdf.GetX()+110, pdf.GetY())
							} else if j == 2 || j == 5 {
								pOptions.Iwidth = 95
								pOptions.Iheight = 54
								// pdf.SetXY(pdf.GetX()+110, pdf.GetY())

								PanelTitleStat(ren.panelImages[i+j].panelName, pdf.GetX()+115, pdf.GetY()-8, 95, 7, 1)
								pdf.SetXY(pdf.GetX()+220, pdf.GetY())
							} else if j == 3 {
								pOptions.Iwidth = 95
								pOptions.Iheight = 54
								// pdf.SetXY(pdf.GetX()-220, pdf.GetY()+65)

								PanelTitleStat(ren.panelImages[i+j].panelName, pdf.GetX()-215, pdf.GetY()+60, 95, 7, 2)
							}
						}
						pdf.ImageOptions(ren.panelImages[i+j].imageDir, pdf.GetX()+5, pdf.GetY(), pOptions.Iwidth, pOptions.Iheight, false, opt, 0, "") //iHeight, iWidth
					}
					pOptions.Iheight = 180
					pOptions.Iwidth = 325
				}
				if pOptions.Iheight == 100 || pOptions.Iheight == 0 || pOptions.Iheight == 120 {
					if statPanelsCount <= 4 {
						i += statPanelsCount - 1
					} else {
						i += 3
					}
				} else if pOptions.Iheight == 180 {
					if statPanelsCount <= 6 {
						i = i + statPanelsCount - 1
					} else {
						i = i + 5
					}
				}
			} else {
				pdf.ImageOptions(ren.panelImages[i].imageDir, pdf.GetX(), pdf.GetY()+5, pOptions.Iwidth, pOptions.Iheight, false, opt, 0, "") //iHeight, iWidth
			}
			// pdf.ImageOptions(ren.panelImages[i].imageDir, pdf.GetX(), pdf.GetY()+5, pOptions.Iwidth, pOptions.Iheight, false, opt, 0, "") //iHeight, iWidth
		} else {
			pdf.SetX(pOptions.RenderErrorSetX)           //RenderErrorSetX
			pdf.SetFont("Arial", "", pOptions.FontSize1) // fontsize1
			pdf.SetTextColor(255, 77, 77)
			pdf.Ln(pOptions.LineBreak5) // //LineBreak5
			pdf.MultiCell(0, 5, "Unable to render image", "", "C", false)
			pdf.SetTextColor(0, 0, 0)
			pdf.Ln(pOptions.LineBreak5) //LineBreak5
		}
		halfPageCounter += 1
		pdf.Ln(pOptions.LineBreak5) //LineBreak5
	}
	pdf.AliasNbPages("")
	// if _, err := os.Stat(ren.PdfName); err == nil {
	// log.Fatalf("File %s already exists. Aborting to prevent overwrite.", filename)
	// if strings.HasSuffix(ren.PdfName, ".pdf") {
	newFilename := strings.TrimSuffix(ren.PdfName, ".pdf") + "_rendered.pdf"
	// fmt.Println(newFilename)
	err = pdf.OutputFileAndClose(newFilename)
	return newFilename, err
	// }
	// }
	// err = pdf.OutputFileAndClose(ren.PdfName)
	// return ren.PdfName, err
}

func getCountOfStatPanels(index int, panels []*panelImage) int {
	if len(panels) > index {
		if panels[index].panelType == "stat" {
			if len(panels)-1 == index {
				return 1
			}
			return getCountOfStatPanels(index+1, panels) + 1
		}
	} else {
		if panels[index].panelType == "stat" {
			return 1
		}
	}
	return 0
}

func generatePieItems(fileData [][]string) []opts.PieData {
	items := make([]opts.PieData, 0)
	for i := 0; i < len(fileData); i++ {
		items = append(items, opts.PieData{Name: fileData[i][0], Value: fileData[i][1]})
	}
	return items
}

func (ren *RenderPdf) AddPieChart(panelName string, fileData [][]string) error {
	fileData = transpose(fileData)

	pie := charts.NewPie()
	pie.SetGlobalOptions(
		charts.WithInitializationOpts(opts.Initialization{
			Width:  "1080px",
			Height: "720px",
		}),
		charts.WithTitleOpts(opts.Title{
			Title: panelName,
		}),
		charts.WithLegendOpts(opts.Legend{
			Show:   true,
			Bottom: "20%",
			TextStyle: &opts.TextStyle{
				FontSize: 15,
			},
		}),
	)
	pie.SetGlobalOptions(
		charts.WithTitleOpts(opts.Title{Title: panelName}),
	)
	pie.AddSeries(panelName, generatePieItems(fileData)).
		SetSeriesOptions(
			charts.WithLabelOpts(opts.Label{
				Show:      true,
				Formatter: "{b}: {c}",
			}),
			charts.WithPieChartOpts(opts.PieChart{
				Radius: []string{"26%", "55%"},
				Center: []string{"50%", "35%"},
			}),
		)

	filename := path.Join(ren.dataLoc, panelName)
	f, _ := os.Create(filename + ".html")
	pie.Render(f)

	pngPath, err := savePNG(filename)
	if err != nil {
		ren.log.Error("Error: savePNG", "AddPieChart", err)
		return err
	}
	// ren.imageDirs = append(ren.imageDirs, pngPath+".png")
	panel := &panelImage{
		imageDir:  pngPath + ".png",
		panelType: "grafana-piechart-panel",
	}
	ren.panelImages = append(ren.panelImages, panel)
	return err
}

func transpose(slice [][]string) [][]string {
	xl := len(slice[0])
	yl := len(slice)
	result := make([][]string, xl)
	for i := range result {
		result[i] = make([]string, yl)
	}
	for i := 0; i < xl; i++ {
		for j := 0; j < yl; j++ {
			result[i][j] = slice[j][i]
		}
	}
	return result
}

func generateLineItems2(line []string) []opts.LineData {
	items := make([]opts.LineData, 0)
	for i := 0; i < len(line); i++ {
		items = append(items, opts.LineData{Value: line[i]})
	}
	return items
}

func (ren *RenderPdf) AddLineChart(panelName, timezone string, fileData [][]string) error {
	fileDataT := transpose(fileData)
	line := charts.NewLine()

	line.SetGlobalOptions(
		charts.WithInitializationOpts(opts.Initialization{
			Theme:  types.ThemeWesteros,
			Width:  "1200px",
			Height: "800px",
		}),
		charts.WithTitleOpts(opts.Title{
			Title:    panelName,
			Subtitle: "\n" + fileDataT[0][1] + "  to  " + fileDataT[0][len(fileDataT[0])-1] + ", timezone: " + timezone,
			Left:     "5%",
		}),

		charts.WithXAxisOpts(opts.XAxis{
			AxisLabel: &opts.AxisLabel{
				Show:         true,
				Rotate:       20,
				ShowMinLabel: true,
				ShowMaxLabel: true,
				FontWeight:   "bold",
				Margin:       0,
			},
		}),
		charts.WithGridOpts(
			opts.Grid{
				Left:   "80px",
				Right:  "80px",
				Top:    "80px",
				Bottom: "300px",
			},
		),
		charts.WithLegendOpts(opts.Legend{
			Show:   true,
			Bottom: "20%",
			TextStyle: &opts.TextStyle{
				FontSize:  15,
				FontStyle: "bold",
			},
		}),
	)

	line.SetXAxis(changeTimeFormatArr(fileDataT[0][1:]))
	for i := range fileDataT {
		if i > 0 {
			line.AddSeries(fileDataT[i][0], generateLineItems2(fileDataT[i][1:]))
		}
	}
	line.SetSeriesOptions(
		charts.WithLineChartOpts(opts.LineChart{Smooth: true, ShowSymbol: true, ConnectNulls: true}),
	)

	filename := path.Join(ren.dataLoc, panelName)

	f, _ := os.Create(filename + ".html")
	line.Render(f)
	pngPath, err := savePNG(filename)
	if err != nil {
		ren.log.Error("Error: savePNG", "AddLineChart", err)
		return err
	}
	// ren.imageDirs = append(ren.imageDirs, pngPath+".png")
	panel := &panelImage{
		imageDir:  pngPath + ".png",
		panelType: "graph",
	}
	ren.panelImages = append(ren.panelImages, panel)
	return err
}

func (ren *RenderPdf) AddTableChart(panelName, timezone string, fileData [][]string) error {
	// fileDataT := transpose(fileData)
	htmlTemplate := `
	<!DOCTYPE html>
	<html>
	<head>
		<title>2D Array HTML Table</title>
	</head>
	<body>
		<table border="1">
			{{range .}}
				<tr>
					{{range .}}
						<td>{{.}}</td>
					{{end}}
				</tr>
			{{end}}
		</table>
	</body>
	</html>
	`

	filename := path.Join(ren.dataLoc, panelName)
	file, err := os.Create(filename + ".html")
	if err != nil {
		ren.log.Error("Error: unable to create file "+filename, "AddLineChart", err)
		return err
	}
	defer file.Close()

	tmpl, err := template.New("index").Parse(htmlTemplate)
	if err != nil {
		ren.log.Error("Error: in creating template "+filename, "AddLineChart", err)
		return err
	}
	err = tmpl.Execute(file, fileData)
	if err != nil {
		ren.log.Error("Error: in executing html template "+panelName, "AddLineChart", err)
		return err
	}

	pngPath, err := savePNG(filename)
	if err != nil {
		ren.log.Error("Error: savePNG", "AddLineChart", err)
		return err
	}
	// ren.imageDirs = append(ren.imageDirs, pngPath+".png")
	panel := &panelImage{
		imageDir:  pngPath + ".png",
		panelType: "table",
	}
	ren.panelImages = append(ren.panelImages, panel)
	return err
}

func changeTimeFormatArr(timevs []string) []string {
	for i, timev := range timevs {
		timev, err := changeTimeFormat(timev)
		if err != nil {
			continue
		}
		timevs[i] = timev
		// layout := "2006-01-02 15:04:05 -0700 MST"
		// t, err := time.Parse(layout, timev)
		// if err != nil {
		// 	continue
		// }
		// timevs[i] = t.Format("2 Jan 2006 15:04")
	}
	return timevs
}

func changeTimeFormat(timev string) (string, error) {
	layout := "2006-01-02 15:04:05 -0700 MST"
	t, err := time.Parse(layout, timev)
	if err != nil {
		return "", err
	}
	return t.Format("2 Jan 2006 15:04"), err
}

func savePNG(file string) (abs string, err error) {
	// get full path of file
	abs, err = filepath.Abs(file)
	if err != nil {
		return
	}

	// create context
	ctx, cancel := chromedp.NewContext(
		context.Background(),
		// chromedp.WithDebugf(log.Printf),
	)
	defer cancel()

	// screenshot buffer
	var buf []byte

	// capture entire browser viewport, returning png with quality=100
	task := chromedp.Tasks{
		// use file:// for a local file
		chromedp.Navigate("file://" + abs + ".html"),
		// set resolution for screenshot
		// chromedp.EmulateViewport(1200, 800),
		// chromedp.EmulateViewport(3840, 2160),
		chromedp.EmulateViewport(2160, 800),
		// take screenshot
		chromedp.FullScreenshot(&buf, 100),
		// chromedp.EmulateViewportOption
	}

	// run tasks
	if err = chromedp.Run(ctx, task); err != nil {
		return
	}
	// write png
	if err = ioutil.WriteFile(abs+".png", buf, 0644); err != nil {
		return
	}
	return
}

type RenderProperties struct {
	orgId    int64
	from     int64
	to       int64
	panelId  int64
	width    int64
	height   int64
	timezone string
	uid      string
	slug     string
}

type PanelProperties struct {
	panelName        string
	panelType        string
	panelDescription string
}

type ImageRenderer struct {
	renpdf     *RenderPdf
	renPrpts   *RenderProperties
	panelPrpts *PanelProperties
}

func NewImageRenderer(renpdf *RenderPdf, orgId, from, to, panelId, width, height int64, timezone, uid, slug, panelType, panelName, panelDescription string) *ImageRenderer {
	return &ImageRenderer{
		renpdf:     renpdf,
		renPrpts:   &RenderProperties{orgId: orgId, from: from, to: to, panelId: panelId, height: height, width: width, timezone: timezone, uid: uid, slug: slug},
		panelPrpts: &PanelProperties{panelName: panelName, panelType: panelType, panelDescription: panelDescription},
	}
}

// using rendering service to get image
func (iren *ImageRenderer) AddImageFromRenderingService(renderService rendering.Service, filter string) (err error) {
	// Todo: update orgId when using multiTenant
	renderOpts := rendering.Opts{
		Width:           int(iren.renPrpts.width),
		Height:          int(iren.renPrpts.height),
		Timeout:         setting.AlertingNotificationTimeout / 2,
		OrgId:           1,
		OrgRole:         models.ROLE_ADMIN,
		ConcurrentLimit: setting.AlertingRenderLimit,
		Timezone:        iren.renPrpts.timezone,
	}
	renderOpts.Path = fmt.Sprintf("d-solo/%s?orgId=%d&panelId=%d&from=%d&to=%d", iren.renPrpts.uid, 1, iren.renPrpts.panelId, iren.renPrpts.from, iren.renPrpts.to)
	// fmt.Println(renderOpts.Width, renderOpts.Height)
	// fmt.Println("Rendering report panel image", iren.renPrpts.uid, iren.renPrpts.panelId)
	// start := time.Now()
	if filter != "" {
		renderOpts.Path = renderOpts.Path + "&" + filter
	}
	// fmt.Println("renderOpts.Path", renderOpts.Path)
	result, err := renderService.Render(context.Background(), renderOpts)
	if err != nil {
		return err
	}
	// fmt.Println("result.FilePath", result.FilePath)
	// result = nil
	if result.FilePath == "" {
		return errors.New("empty image dir")
	}
	// took := time.Since(start)
	panel := &panelImage{
		imageDir:         result.FilePath,
		panelType:        iren.panelPrpts.panelType,
		panelName:        iren.panelPrpts.panelName,
		panelDescription: iren.panelPrpts.panelDescription,
	}
	iren.renpdf.panelImages = append(iren.renpdf.panelImages, panel)
	// fmt.Println("Rendering report panel image took", took)
	return
}

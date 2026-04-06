package preparechart

import (
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/grafana/grafana/pkg/infra/log"
	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/setting"
	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/col"
	"github.com/johnfercher/maroto/v2/pkg/components/image"
	"github.com/johnfercher/maroto/v2/pkg/components/row"
	"github.com/johnfercher/maroto/v2/pkg/components/text"
	"github.com/johnfercher/maroto/v2/pkg/config"
	"github.com/johnfercher/maroto/v2/pkg/consts/align"
	"github.com/johnfercher/maroto/v2/pkg/consts/border"
	"github.com/johnfercher/maroto/v2/pkg/consts/breakline"
	"github.com/johnfercher/maroto/v2/pkg/consts/fontstyle"
	"github.com/johnfercher/maroto/v2/pkg/consts/pagesize"
	"github.com/johnfercher/maroto/v2/pkg/core"
	"github.com/johnfercher/maroto/v2/pkg/props"
	"github.com/pdfcpu/pdfcpu/pkg/api"
)

type RenderTablePdf struct {
	panel         TablePanel
	dataLoc       string
	PdfName       string
	log           log.Logger
	adhoc         bool
	dashboardName string
	from          string
	to            string
	logopath      string
}

type TableHeaderInfo struct {
	EmailId       string
	ReportName    string
	DashboardName string
	ReportType    string
	Timezone      string
	FromTime      string
	ToTime        string
	Duration      string
	PanelName     string
	Filters       string
	// Schedule      string
	// Filters       []map[string]string
}

type TableAlignments struct {
	pageSize        string
	logoSize        int
	logoLeft        int
	infoFieldLeft   float64
	infoValueLeft   float64
	panelTitleSize  int
	headerFieldSize int
	headerValueSize int
	headerTop       int
	columnSize      int
}

type fieldConfigHyperLink struct {
	url    string
	embeds map[string]int
}

// String method to format the struct as a string
func (t TableAlignments) String() string {
	return fmt.Sprintf(
		"TableAlignments{ pageSize: %q, logoSize: %d, logoLeft: %d, infoFieldLeft: %.2f, infoValueLeft: %.2f, panelTitleSize: %d, headerFieldSize: %d, headerValueSize: %d, headerTop: %d }",
		t.pageSize, t.logoSize, t.logoLeft, t.infoFieldLeft, t.infoValueLeft, t.panelTitleSize, t.headerFieldSize, t.headerValueSize, t.headerTop,
	)
}

func NewTableAlignments(pageSize string) TableAlignments {
	if pageSize == "A1" {
		return TableAlignments{
			pageSize: pageSize,
			logoSize: 18,
			// logoLeft:      250,
			infoFieldLeft:   5,
			infoValueLeft:   1,
			panelTitleSize:  5,
			headerFieldSize: 8,
			headerValueSize: 8,
			headerTop:       2,
			columnSize:      2,
			// infoValueLeft: 0,
		}
	}
	if pageSize == "A3" {
		return TableAlignments{
			pageSize: pageSize,
			logoSize: 9,
			// logoLeft:      100,
			infoFieldLeft:   9,
			infoValueLeft:   1,
			panelTitleSize:  3,
			headerFieldSize: 11,
			headerValueSize: 11,
			headerTop:       1,
			columnSize:      1,
			// infoValueLeft: -20
		}
	}
	return TableAlignments{}
}

func NewTableHeaderInfo(EmailId, ReportName, DashboardName, ReportType, Timezone, FromTime, ToTime, Duration, Schedule, PanelName, Filters string) TableHeaderInfo {
	return TableHeaderInfo{
		ReportName:    ReportName,
		EmailId:       EmailId,
		DashboardName: DashboardName,
		ReportType:    ReportType,
		Timezone:      Timezone,
		FromTime:      FromTime,
		ToTime:        ToTime,
		Duration:      Duration,
		PanelName:     PanelName,
		Filters:       Filters,
	}
}

type TablePanel struct {
	length           int64
	width            int64
	pages            int64
	panelDescription string
	panelName        string
	header           []string
	columns          []column
}
type column struct {
	header string
	values []string
}

type RenderTablePdfInf interface {
	PrepareTable(data [][]string, tableinfo TableHeaderInfo, Description, PanelName string, hyperlinks map[string]string, fieldConfigs []*models.FieldConfig) (fullPdfName string)
	PrepareEmptyReport(tableinfo TableHeaderInfo) (fullPdfName string, err error)
	// SetTablePanel(panelDescription, panelName string)
}

func NewRenderTablePdf(pdfFilename, reportName, dashboardName, logopath string, adhoc bool) RenderTablePdfInf {
	locArr := strings.Split(pdfFilename, "/")
	dataLoc := strings.Join(locArr[:len(locArr)-1], "/")
	pdfFile := strings.Join(locArr[len(locArr)-1:], "/")
	return &RenderTablePdf{
		panel:         TablePanel{},
		dataLoc:       dataLoc,
		PdfName:       pdfFile,
		log:           log.New("report: renderTablePdf"),
		adhoc:         adhoc,
		dashboardName: dashboardName,
		from:          "",
		to:            "",
		logopath:      logopath,
	}
}

func removeEmptyPage(renderedImagePdf string) (err error) {
	err = api.RemovePagesFile(renderedImagePdf, renderedImagePdf, []string{strconv.Itoa(1)}, nil)
	if err != nil {
		fmt.Println(err)
	}
	return
}

func MergePdfs(renderedImagePdf string, allPdfs []string, download, noRenderedPanels bool) (err error) {
	// Log := log.New("reportChart")
	// var tmpName string
	// if download {
	// 	tmpName = "sample.pdf"
	// } else {
	// 	tmpName = renderedImagePdf
	// }

	// fmt.Println("allPdfs", renderedImagePdf, allPdfs)
	// fmt.Println(os.Stat(renderedImagePdf))
	// defer func() {
	// 	if rec := recover(); rec != nil {
	// 		Log.Error("Reporting: Unable to MergePdfs", "recover()", rec)
	// 		Log.Error("Reporting: Backtrace", "recover()", string(debug.Stack()))
	// 	}
	// }()
	m := getSimpleMaroto()
	document, err := m.Generate()
	if err != nil {
		return err
	}

	if renderedImagePdf != "" {
		if _, err := os.Stat(renderedImagePdf); !errors.Is(err, os.ErrNotExist) {
			savedPdf, err := os.ReadFile(renderedImagePdf)
			if err != nil {
				return err
			}
			err = document.Merge(savedPdf)
			if err != nil {
				return err
			}
		}
	}

	for i := range allPdfs {
		// fmt.Println(i, allPdfs[i])
		if allPdfs[i] == renderedImagePdf {
			continue
		}
		if _, err := os.Stat(allPdfs[i]); !errors.Is(err, os.ErrNotExist) {
			newPdf, err := os.ReadFile(allPdfs[i])
			if err != nil {
				return err
			}
			err = document.Merge(newPdf)
			if err != nil {
				return err
			}
		}
	}
	// renderedImagePdf = strings.Split(renderedImagePdf, ".")[0] + "Merged" + ".pdf"

	// _, err = os.Stat(renderedImagePdf)
	// if errors.Is(err, os.ErrNotExist) {
	err = document.Save(renderedImagePdf)
	if err != nil {
		return err
	}
	err = removeEmptyPage(renderedImagePdf)
	if err != nil {
		return err
	}
	// }
	return
}

func MergePdfs2(renderedImagePdf string, allPdfs []string, download, noRenderedPanels bool) (err error) {
	api.DisableConfigDir()

	// Log := log.New("reportChart")
	var finalFiles []string
	if len(allPdfs) <= 0 {
		return
	}
	// defer func() {
	// 	if rec := recover(); rec != nil {
	// 		Log.Error("Reporting: Unable to MergePdfs", "recover()", rec)
	// 		Log.Error("Reporting: Backtrace", "recover()", string(debug.Stack()))
	// 	}
	// }()

	for i := range allPdfs {
		if allPdfs[i] == renderedImagePdf {
			continue
		}
		if _, err := os.Stat(allPdfs[i]); !errors.Is(err, os.ErrNotExist) {
			f, err1 := os.Open(allPdfs[i])
			if err1 != nil {
				fmt.Println("Failed to open file:", err1)
				return err1
			}
			defer f.Close()

			// Validate PDF structure
			err = api.ValidateFile(allPdfs[i], nil)
			if err != nil {
				fmt.Println("PDF is corrupted or invalid:", err)
			} else {
				// fmt.Println("PDF is valid", allPdfs[i])
				finalFiles = append(finalFiles, allPdfs[i])
			}
		}
	}
	// conf := pdfcpu.config()
	// err = api.EnsureDefaultConfigAt(setting.DataPath)
	// if err != nil {
	// 	// Log.Error("Reporting:", "DisableConfigDir", err)
	// 	return
	// }
	// Log.Info("start of api.MergeAppendFile")
	if len(finalFiles) <= 0 {
		return
	}
	// fmt.Println("finalFiles", len(finalFiles), len(allPdfs), finalFiles, renderedImagePdf)
	err = api.MergeAppendFile(finalFiles, renderedImagePdf, false, nil)
	if err != nil {
		// fmt.Println(err)
		// Log.Error("Reporting: MergeAppendFile", renderedImagePdf, err)
		return
	}
	for i := range allPdfs {
		os.Remove(allPdfs[i])
	}
	// Log.Info("end of api.MergeAppendFile")
	return
}

// func (rtp *RenderTablePdf) SetTablePanel(panelDescription, panelName string) {
// 	rtp.panel = TablePanel{}
// 	rtp.panel.panelDescription = panelDescription
// 	rtp.panel.panelName = panelName
// }

func (rtp *RenderTablePdf) PrepareTable(data [][]string, tableinfo TableHeaderInfo, Description, PanelName string, hyperlinks map[string]string, fieldConfigs []*models.FieldConfig) (fullPdfName string) {
	// Description = ""
	if len(data) <= 0 {
		return
	}
	var pageSize string
	if len(data[0]) < 5 {
		pageSize = "A3"
	} else {
		pageSize = "A1"
	}
	// fmt.Println(data)

	tableAlign := NewTableAlignments(pageSize)

	m := getMoroto(len(data[0]))

	addHeader(m, rtp.logopath, tableinfo, tableAlign)
	// fmt.Println("PanelName", PanelName)
	// panelNameCol := text.NewCol(tableAlign.panelTitleSize, PanelName, props.Text{Size: 13, Style: fontstyle.Bold, Align: align.Center})
	// panelNameRow := row.New(10).Add(panelNameCol)
	// m.AddRows(panelNameRow)

	if Description != "" {
		panelDiscCol := text.NewCol(tableAlign.panelTitleSize, Description, props.Text{Size: 10, Style: fontstyle.Bold, Left: 2, Top: 1, Align: align.Left})
		panelDiscRow := row.New(10).Add(panelDiscCol)
		m.AddRows(panelDiscRow)
	}

	thresholds := getThresholds(data[0], fieldConfigs)

	rtp.getTableInRows(m, tableAlign, data, hyperlinks, thresholds)

	document, err := m.Generate()
	if err != nil {
		rtp.log.Error(err.Error())
	}
	pdfName := strings.TrimSuffix(rtp.PdfName, ".pdf")
	fullPdfName = filepath.Join(rtp.dataLoc, pdfName) + "_" + PanelName + ".pdf"
	// fmt.Println(rtp.dataLoc + "/" + rtp.PdfName + " " + PanelName + ".pdf")
	err = document.Save(fullPdfName)
	// err = document.Save(rtp.dataLoc + "/" + "testing.pdf")
	if err != nil {
		rtp.log.Error(err.Error())
	}
	return fullPdfName
}

func (rtp *RenderTablePdf) PrepareEmptyReport(tableinfo TableHeaderInfo) (fullPdfName string, err error) {
	// Description = ""

	pageSize := "A3"
	tableAlign := NewTableAlignments(pageSize)
	m := getMoroto(2)

	addHeader(m, rtp.logopath, tableinfo, tableAlign)

	panelDiscCol := text.NewCol(tableAlign.panelTitleSize, "No data exists in selected time period", props.Text{Size: 10, Style: fontstyle.Bold, Left: 2, Top: 1, Align: align.Left})
	panelDiscRow := row.New(10).Add(panelDiscCol)
	m.AddRows(panelDiscRow)
	// m.GetStructure()
	document, err := m.Generate()
	if err != nil {
		rtp.log.Error(err.Error())
		return
	}
	pdfNameArr := strings.Split(rtp.PdfName, ".")
	pdfName := strings.Join(pdfNameArr[:len(pdfNameArr)-1], ".")
	fullPdfName = filepath.Join(rtp.dataLoc, pdfName) + "_table.pdf"
	err = document.Save(fullPdfName)
	if err != nil {
		rtp.log.Error(err.Error())
	}
	return
}

func getSimpleMaroto() core.Maroto {
	cfg := config.NewBuilder().Build()
	mrt := maroto.New(cfg)
	m := maroto.NewMetricsDecorator(mrt)
	return m
}

func getMoroto(gridSize int) (m core.Maroto) {
	var pageSize string = "A3"
	var size pagesize.Type

	if gridSize > 10 {
		pageSize = "A1"
	}
	if pageSize == "A1" {
		size = pagesize.A1 //default A3
	} else if pageSize == "A3" {
		size = pagesize.A3 //default A3
	}

	cfg := config.NewBuilder().
		// WithPageNumber("Page {current} of {total}", props.RightBottom).
		// WithMargins(10, 15, 10).
		WithPageNumber(props.PageNumber{Place: props.RightBottom}).
		WithLeftMargin(10).
		WithTopMargin(15).
		WithRightMargin(10).
		WithPageSize(size).
		// WithDebug(true).
		WithMaxGridSize(gridSize).
		Build()

	// darkGrayColor := getDarkGrayColor()
	mrt := maroto.New(cfg)
	m = maroto.NewMetricsDecorator(mrt)
	return
}

// header logo and table
func addHeader(m core.Maroto, logopath string, tableinfo TableHeaderInfo, tableAlign TableAlignments) {
	// fmt.Println(m.GetStructure().GetData().Details["maroto_dimension_width"])
	// fmt.Println(m.GetStructure().GetData().Details["maroto_dimension_width"].(float64) == 210)

	logoImage := image.NewFromFile(logopath, props.Rect{
		Left: float64(tableAlign.logoLeft),
		// Top:     2,
		Center:  false,
		Percent: 90,
	})
	c := col.New(tableAlign.logoSize).Add(logoImage)

	var infoRow []core.Row
	v := reflect.ValueOf(tableinfo)

	// config := &entity.Config{
	// 	Dimensions: &entity.Dimensions{Width: 2, Height: 2},
	// }
	// tableAlign.infoFieldLeft = 0
	// fmt.Println("tableAlign.String()", tableAlign.String())

	for i := 0; i < v.NumField(); i++ {
		// fmt.Println(i, v.Type().Field(i).Name, v.Field(i).String(), tableAlign.infoValueLeft)
		// if v.Type().Field(i).Name == "Filters" {
		// 	continue
		// }
		if v.Type().Field(i).Name == "Schedule" {
			continue
		}
		if v.Field(i).String() == "" {
			continue
		}
		r := row.New(7).Add(
			// col.New(3),
			// col.New(2).Add(),
			text.NewCol(tableAlign.columnSize, v.Type().Field(i).Name, props.Text{Size: float64(tableAlign.headerFieldSize), Top: float64(tableAlign.headerTop), Left: tableAlign.infoFieldLeft, Align: align.Left}),
			text.NewCol(20, v.Field(i).String(), props.Text{Size: float64(tableAlign.headerValueSize), Top: float64(tableAlign.headerTop), Left: tableAlign.infoValueLeft, Align: align.Left}),
		)
		if i%2 == 0 {
			gray := getGrayColor()
			r.WithStyle(&props.Cell{BackgroundColor: gray})
		}
		// else {
		// r.WithStyle(&props.Cell{BorderType: border.Full})
		// }
		// r.Render(row.New(2), entity.Cell{})
		infoRow = append(infoRow, r)
	}
	// m.RegisterHeader(row.New(15).Add(c))
	m.AddRows(row.New(15).Add(c))
	m.AddRows(text.NewRow(5, "", props.Text{}))
	m.AddRows(infoRow...)
	m.AddRows(text.NewRow(10, "", props.Text{}))
	// m.GetStructure()
}

func getLocalIP() (string, error) {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "", err
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String(), nil
}

func (rtp *RenderTablePdf) getFullHyperLinks(hyperlinks map[string]string, headers []string) []fieldConfigHyperLink {
	localIP, err := getLocalIP()
	if err != nil {
		rtp.log.Error("unable to get localIP address for tableInpdf hyperlink")
		rtp.log.Error(err.Error())
		return nil
	}
	fieldConfigHyperLinks := make([]fieldConfigHyperLink, len(headers))
	for i, v := range headers {
		if link, ok := hyperlinks[v]; ok && link != "" {
			// fmt.Println(link, v)
			refull := regexp.MustCompile(`\$\{(.*?)\}`)
			matchesfull := refull.FindAllStringSubmatch(link, -1)
			fieldConfigHyperLinks[i].url = fmt.Sprint(setting.Protocol) + "://" + localIP + ":" + setting.HttpPort + link
			fieldConfigHyperLinks[i].embeds = make(map[string]int)
			for _, match := range matchesfull {
				key := strings.Split(match[1], ".")
				for k, v2 := range headers {
					if v2 == key[len(key)-1] {
						// fieldConfigInsights[i].url = refull.ReplaceAllString(fieldConfigInsights[i].url, "%s")
						fieldConfigHyperLinks[i].embeds[match[0]] = k
					}
				}
				// fmt.Println(match[0], match[1])
			}
		}
		// fmt.Println(fieldConfigHyperLinks[i])
	}
	return fieldConfigHyperLinks
}

// table
func (rtp *RenderTablePdf) getTableInRows(m core.Maroto, tableAlign TableAlignments, data [][]string, hyperlinks map[string]string, thresholds map[int]map[int]string) {
	fieldConfigHyperLinks := rtp.getFullHyperLinks(hyperlinks, data[0])
	colLength := len(data[0])
	rowLength := len(data)

	var batchsize int
	var lastSeq int

	for lastSeq <= rowLength {
		batchsize = 50
		lastSeq = appendBatch(batchsize, lastSeq, colLength, data, m, fieldConfigHyperLinks, thresholds)

		// fmt.Println("lastSeq", lastSeq)
		// if lastSeq == 0 {
		// 	// A4 = 100, A3 = 37
		// 	if tableAlign.pageSize == "A1" {
		// 		batchsize = 29
		// 	} else {
		// 		batchsize = 29
		// 	}
		// 	// fmt.Println(tableAlign.pageSize, batchsize)
		// 	lastSeq = appendBatch(batchsize, lastSeq, colLength, data, m)
		// } else {
		// 	// A3 - 47
		// 	if tableAlign.pageSize == "A1" {
		// 		batchsize = 49
		// 	} else {
		// 		batchsize = 37
		// 	}
		// 	// fmt.Println(tableAlign.pageSize, batchsize)
		// 	lastSeq = appendBatch(batchsize, lastSeq, colLength, data, m)
		// }
		// fmt.Println("lastSeq, rowLength", lastSeq, rowLength)
		// lastSeq = appendBatch(batchsize, lastSeq, colLength, data, m)
	}
}

func appendBatch(batchsize, seq, noOfColumns int, data [][]string, m core.Maroto, fclink []fieldConfigHyperLink, thresholds map[int]map[int]string) (lastseq int) {
	// fmt.Println("batchsize, seq", batchsize, seq)
	gray := getGrayColor()
	bgcolor := gray

	// if seq != 0 {
	// 	// data[0][1] = data[0][1] + data[0][1] + data[0][1] + data[0][1] + data[0][1]
	// 	// var colCellLength int = 10
	// 	// for j := 0; j < noOfColumns; j++ {
	// 	// 	if colCellLength < len(data[0][j]) {
	// 	// 		colCellLength = len(data[0][j])
	// 	// 	}
	// 	// 	// rowHeight = len(data[0][1])
	// 	// }
	// 	m.GetStructure()
	// 	var contents []core.Col
	// 	// contents = append(contents, text.NewCol(1, fmt.Sprint(seq), props.Text{Top: 1, Left: 1.5, Size: 9}))
	// 	for i := 0; i < noOfColumns; i++ {
	// 		contents = append(contents, text.NewCol(1, data[0][i], props.Text{Top: 1.5, Left: 1.5, Style: fontstyle.Bold, Size: 9, Align: align.Left}).
	// 			WithStyle(&props.Cell{BorderType: border.Full, BackgroundColor: gray}),
	// 		)
	// 	}
	// 	// fmt.Println("noOfColumns", noOfColumns)

	// 	// if
	// 	// if colCellLength > 180 {
	// 	// 	colCellLength = 30
	// 	// }
	// 	// fmt.Println(colCellLength, len(data[0][1]))
	// 	// m.AddRow(float64(colCellLength), contents...)
	// 	m.AddRow(8, contents...)
	// }

	for i := seq; i < batchsize+seq; i++ {
		// fmt.Println("i, batchsize", i, batchsize, seq, len(data))
		if len(data) <= i {
			// fmt.Println("break")
			break
		}
		var rowHeight float64 = 10
		var totalRowContent int
		var longestCell int
		// fmt.Println("i, batchsize", i, batchsize)

		var contents []core.Col
		// contents = append(contents, text.NewCol(1, fmt.Sprint(i), props.Text{Top: 1, Left: 1.5, Size: 9, BreakLineStrategy: breakline.DashStrategy}))

		for j := 0; j < noOfColumns; j++ {
			if longestCell < len(data[i][j]) {
				longestCell = len(data[i][j])
			}
			totalRowContent += len(data[i][j])

			propText := props.Text{Top: 3, Left: 1.5, Size: 9, BreakLineStrategy: breakline.DashStrategy}
			if i != 0 && fclink[j].url != "" {
				url := fclink[j].url
				for k, v := range fclink[j].embeds {
					// fmt.Println("url", k, v, data[i][v])
					url = strings.ReplaceAll(url, k, data[i][v])
				}
				propText.Hyperlink = &url
				// fmt.Println(*propText.Hyperlink)
			}
			// fmt.Println(thresholds)
			if thres, ok := thresholds[j]; ok && len(thres) > 0 {
				// fmt.Println(i, j, ok, len(thres))
				cellnumneric := extractNumber(data[i][j])

				if cellval, err := strconv.ParseFloat(cellnumneric, 64); err == nil {
					limit := math.MaxFloat64
					limitkey := 0
					for threslimit := range thres {
						if cellval > float64(threslimit) {
							if cellval-float64(threslimit) < limit {
								limitkey = threslimit
								limit = cellval - float64(threslimit)
							}
						}
					}
					colorProp, err := GetRGBAColor(thres[limitkey], 0.4)
					if err == nil {
						bgcolor = colorProp
					}
				}
			} else {
				if i == 0 || i%2 == 0 {
					bgcolor = gray
				} else {
					bgcolor = getWhiteColor()
				}
			}

			if i == 0 {
				propText.Top = 2
				propText.Style = fontstyle.Bold
				propText.Align = align.Left
				contents = append(contents, text.NewCol(1, data[i][j], propText).
					WithStyle(&props.Cell{BorderType: border.Full, BackgroundColor: gray}),
				)
				// props.Text{Top: 2, Left: 1.5, Style: fontstyle.Bold, Size: 9, BreakLineStrategy: breakline.DashStrategy, Align: align.Left}
			} else if i%2 == 0 {
				contents = append(contents, text.NewCol(1, data[i][j], propText).
					WithStyle(&props.Cell{BorderType: border.Full, BackgroundColor: bgcolor}),
				)
			} else {
				contents = append(contents, text.NewCol(1, data[i][j], propText).
					WithStyle(&props.Cell{BorderType: border.Full, BackgroundColor: bgcolor}),
				)
			}
		}
		rowHeight = getRowHieght(noOfColumns, longestCell, totalRowContent)
		// if i%2 == 0 {
		// 	m.AddRow(8, contents...).
		// 		WithStyle(&props.Cell{BackgroundColor: gray})
		// } else {
		// 	m.AddRow(8, contents...)
		// 	// .WithStyle(&props.Cell{BorderType: border.Full})
		// }
		// fmt.Println(longestCell, len(data[0]), noOfColumns, totalRowContent)

		// fmt.Println("len", longestCell, totalRowContent, rowHeight, len(data[0]))
		// m.AddRow(float64(rowHeight/3), contents...)
		m.AddRow(rowHeight, contents...)
		bgcolor = getWhiteColor()
	}
	// fmt.Println(m.GetStructure())
	// m.GetStructure()
	return seq + batchsize
}

// Basic CSS color map (can extend later)
var cssColors = map[string][3]int{
	"red":    {255, 0, 0},
	"green":  {0, 128, 0},
	"blue":   {0, 0, 255},
	"yellow": {255, 255, 0},
	// "black":  {0, 0, 0},
	"white":  {255, 255, 255},
	"orange": {255, 165, 0},
	"purple": {128, 0, 128},
	"gray":   {128, 128, 128},
}

func GetRGBAColor(input string, alpha float64) (*props.Color, error) {
	input = strings.ToLower(strings.TrimSpace(input))
	// Check Named Color
	if rgb, ok := cssColors[input]; ok {
		return &props.Color{Red: rgb[0], Green: rgb[1], Blue: rgb[2]}, nil
	} else if strings.HasPrefix(input, "#") {
		// Check if HEX
		r, g, b, err := hexToRGB(input)
		if err != nil {
			return nil, err
		}
		return &props.Color{Red: r, Green: g, Blue: b}, nil
	}
	return &props.Color{Red: 255, Green: 255, Blue: 255}, nil
}

// HEX -> RGB converter
func hexToRGB(hex string) (int, int, int, error) {
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) != 6 {
		return 0, 0, 0, errors.New("invalid hex format")
	}

	r, _ := strconv.ParseInt(hex[0:2], 16, 0)
	g, _ := strconv.ParseInt(hex[2:4], 16, 0)
	b, _ := strconv.ParseInt(hex[4:6], 16, 0)

	return int(r), int(g), int(b), nil
}

func getThresholds(data []string, fiedConfigs []*models.FieldConfig) map[int]map[int]string {
	// fmt.Println(data, fiedConfigs)
	thresholds := make(map[int]map[int]string)

	for _, field := range fiedConfigs {
		for di, dv := range data {
			if field.FinalizedName == dv || field.AliasName == dv || field.Matcher == dv || field.KeyName == dv {
				thresholds[di] = make(map[int]string)
				thresholds[di] = field.Thresholds
			}
			// else {
			// 	fmt.Println(dv, field)
			// }

		}
	}

	return thresholds
}

func getRowHieght(noOfColumns, longestCell, totalRowContent int) (rowHeight float64) {
	if noOfColumns < 10 {
		switch {
		case longestCell < 30:
			rowHeight = 10
		case longestCell < 45:
			rowHeight = 15
		case longestCell < 60:
			rowHeight = 20
		case longestCell < 70:
			rowHeight = 25
		case longestCell < 100:
			rowHeight = 30
		case longestCell < 200:
			rowHeight = 35
		case longestCell < 256:
			rowHeight = 42
		}
	} else if noOfColumns < 18 {
		switch {
		case longestCell < 27:
			rowHeight = 10
		case longestCell < 43:
			rowHeight = 15
		case longestCell < 57:
			rowHeight = 20
		case longestCell < 70:
			rowHeight = 25
		case longestCell < 100:
			rowHeight = 30
		case longestCell < 200:
			rowHeight = 35
		case longestCell < 256:
			rowHeight = 42
		}

	} else {
		switch {
		case longestCell < 27:
			rowHeight = 10
		case longestCell < 43:
			rowHeight = 20
		case longestCell < 57:
			rowHeight = 25
		case longestCell < 65:
			rowHeight = 30
		case longestCell < 70:
			rowHeight = 35
		case longestCell < 100:
			rowHeight = 40
		case longestCell < 200:
			rowHeight = 45
		case longestCell < 256:
			rowHeight = 50
		}
	}

	if noOfColumns < 10 {
		if totalRowContent > 150 {
			switch {
			case totalRowContent < 200:
				rowHeight = 15
			case totalRowContent < 250:
				rowHeight = 20
			case totalRowContent < 300:
				rowHeight = 22
			case totalRowContent < 350:
				rowHeight = 25 //done
			case totalRowContent < 450:
				rowHeight = 30
			case totalRowContent > 500:
				rowHeight = 40
			}
		}
	} else if noOfColumns < 18 {
		if totalRowContent > 150 {
			switch {
			case totalRowContent < 200:
				rowHeight = 15
			case totalRowContent < 250:
				rowHeight = 20
			case totalRowContent < 300:
				rowHeight = 22
			case totalRowContent < 350:
				rowHeight = 25 //done
			case totalRowContent < 450:
				rowHeight = 30
			case totalRowContent > 650:
				rowHeight = 35
			}
		}
	} else if noOfColumns >= 40 {
		if totalRowContent > 150 {
			switch {
			case totalRowContent < 200:
				rowHeight = 15
			case totalRowContent < 250:
				rowHeight = 20
			case totalRowContent < 300:
				rowHeight = 22
			case totalRowContent < 350:
				rowHeight = 25
			case totalRowContent < 400:
				rowHeight = 30
			case totalRowContent < 500:
				rowHeight = 50
			case totalRowContent > 1000:
				rowHeight = 60
			}
		}
	} else {
		if totalRowContent > 150 {
			switch {
			case totalRowContent < 200:
				rowHeight = 15
			case totalRowContent < 250:
				rowHeight = 20
			case totalRowContent < 300:
				rowHeight = 22
			case totalRowContent < 350:
				rowHeight = 25 //done
			case totalRowContent < 450:
				rowHeight = 30
			case totalRowContent > 500:
				rowHeight = 35
			}
		}
	}
	if rowHeight == 0 {
		return 10
	}
	return
}

func getDarkGrayColor() *props.Color {
	return &props.Color{
		Red:   55,
		Green: 55,
		Blue:  55,
	}
}

func extractNumber(input string) string {
	re := regexp.MustCompile(`([0-9]+\.?[0-9]*)`)
	match := re.FindString(input)
	return match
}

func getGrayColor() *props.Color {
	return &props.Color{
		Red:   200,
		Green: 200,
		Blue:  200,
	}
}

func getWhiteColor() *props.Color {
	return &props.WhiteColor
}

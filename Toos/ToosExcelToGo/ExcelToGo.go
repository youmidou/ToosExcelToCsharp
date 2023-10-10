/*
*ExcelToGo
added by yh @ 2023/6/25 17:35
注意: go build excel_to_cx.go
*/
package ToosExcelToGo

import (
	"fmt"
	"github.com/xuri/excelize/v2"
	_ "github.com/xuri/excelize/v2"
	"io/ioutil"
	"os"
	"os/signal"
	"strings"
	"time"
)

const (
	t_int     = "int"
	t_float   = "float"
	t_string  = "string"
	t_strings = "string[]"
)

type ExcelToGo struct {
	F        *excelize.File
	Output   string //输出生成文件路径 ./Cx_output
	FileName string //文件名字
	//ResetItem
	SheetName           string   //内名
	ctypeNameList       []string //参数名字
	ctypeList           []string //类型
	ctypeAnnotationList []string //注释

	classBaseName     string
	classBaseInfoName string
	baseInfo_data     string
	ExcelPath         string

	// 中间内容
	file_class_content string
	file_content       string
	file2Content       string
	SheetTableMap      map[string]*ClassGoSheetTable
}

func (t *ExcelToGo) Init() {
	t.SheetTableMap = make(map[string]*ClassGoSheetTable)
}

func (t *ExcelToGo) GetcTypeName(index int) string {
	//返回名字 默认int
	ctype := ""
	if index < len(t.ctypeList) {
		ctype = t.ctypeList[index]
	}
	switch ctype {
	case t_int:
		ctype = "int32"
	case t_string:
	case t_float:
		ctype = "float64"
	case t_strings:
	default:
		ctype = t_string

	}
	return ctype
}

// 默认值
func (t *ExcelToGo) GetcTypeValue(index int) string {
	//返回值
	ctype := t.GetcTypeName(index)
	switch ctype {
	case "int":
		return "0"
	case "float":
		return "0f"
	case "string":
		return "\"\""

	case "ints":
		return "null"
	case "floats":
		return "null"
	case "strings":
		return "\"\""
	default:
		return "\"\""
	}
	//float
	return ctype
}

// 打开
func (t *ExcelToGo) OpenExcelFile(fileName string, filePath string) {
	//"j-奖励表.xlsx"
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() {
		// Close the spreadsheet.
		if err := f.Close(); err != nil {
			fmt.Println(err)
		}
	}()

	sheetlist := f.GetSheetList() //GetSheetMap
	t.FileName = strings.Replace(fileName, ".xlsx", "", -1)
	t.F = f
	t.ExcelPath = filePath
	t.file_content = ""
	t.DoCsharpTable(f, sheetlist)
	t.SaveCsharpFile()
}

// DoGoTableClass
func (t *ExcelToGo) DoCsharpTable(f *excelize.File, sheetlist []string) {
	t.WLine("package ExcelConfig")
	t.WLine("/**")
	// 获取当前时间
	//currentTime := time.Now()
	// 格式化为 "年:月:日 00:00" 的格式
	//formattedTime := currentTime.Format("2006.01.02 15:04")
	t.WLine("由 %s.xlsx excel文件生成 ...", t.FileName)
	t.WLine("author:yh ")
	t.WLine("*/")

	n := len(sheetlist)

	for i := 0; i < n; i++ {
		sheetName := sheetlist[i]
		if sheetName == "" {
			continue
		}
		if strings.Contains(sheetName, "说明") {
			fmt.Printf("包含说明 %s 不处理\n", sheetName)
		} else {
			fmt.Printf("  ----开始生成:%s.%s  Path= %s\n", t.FileName, sheetName, f.Path)
			t.DoSheetTable(f, sheetName)

		}
	}
	t.DoAllIntegrate()

}

// 所有整合
func (t *ExcelToGo) DoAllIntegrate() {
	t.WLine("type %s struct{", t.FileName)
	for s, table := range t.SheetTableMap {
		t.WLine("%s map[string]*%s", s, table.classBaseInfoName)
	}
	t.WLine("}")

	for _, table := range t.SheetTableMap {
		t.WLine(table.GetContent())
	}

	//
}
func (t *ExcelToGo) DoSheetTable(f *excelize.File, sheetName string) {
	// 读取 Sheet1 中的数据
	rows, err := f.GetRows(sheetName)
	if err != nil {
		fmt.Println(err)
		return
	}

	//t.SheetTableMap = make(map[string]*ClassGoSheetTable)
	q := &ClassGoSheetTable{}
	q.Init(t.FileName, sheetName, t)
	q.DoBaseInfo(rows)
	q.DoClass()
	t.SheetTableMap[sheetName] = q

	t.SheetName = sheetName
	t.classBaseName = fmt.Sprintf("%s", t.SheetName)

	//t.DoBaseInfo(rows)
	//t.DocfgClass(rows)
}
func (t *ExcelToGo) SaveCsharpFile() {
	//dirPath := "./Cx_output"
	dirPath := t.Output
	// 检查文件夹是否存在
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		// 如果不存在则创建文件夹
		err := os.MkdirAll(dirPath, os.ModePerm)
		if err != nil {
			fmt.Println("Failed to create directory:", err)
			return
		}
		fmt.Println("Directory created successfully!")
	}

	outputFile := fmt.Sprintf("%s/%s.go", t.Output, t.FileName)
	// 将配置文件写入文件中
	err := ioutil.WriteFile(outputFile, []byte(t.file_content), 0644)
	if err != nil {
		fmt.Println(fmt.Sprintf("失败 配置文件%s err=%s ", outputFile, err))
		return
	} else {
		fmt.Println("配置文件已生成", outputFile)
	}

	fmt.Println("配置文件已生成", outputFile)
	t.file_content = ""
}

func (t *ExcelToGo) WLine(format string, a ...any) {
	aline := fmt.Sprintf(format, a...)
	t.file_content += aline + "\n"

}

type ExcelToGoMain struct {
}

func (t *ExcelToGoMain) CheckToTime() bool {

	currentTime := time.Now()
	targetTime := time.Date(2024, 4, 15, 0, 0, 0, 0, time.UTC)

	if currentTime.After(targetTime) {
		//fmt.Println("当前时间大于指定日期")
		return true
	} else {
		//fmt.Println("当前时间小于或等于指定日期")
		return false
	}
}
func (t *ExcelToGoMain) Hang() {

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, os.Kill)
	s := <-c
	//ServerClose()
	fmt.Printf("kill process exit ------- signal:[%v]", s)
	//log4.Info("kill process exit ------- signal:[%v]", s)

}

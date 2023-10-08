package main

import (
	"ToosExcelToCsharp/sys_json"
	"fmt"
	"github.com/xuri/excelize/v2"
	_ "github.com/xuri/excelize/v2"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	m := &ExcelToGoMain{}

	dirPath := "./excel"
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

	files, err := os.Open(dirPath)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer files.Close()

	fileNames, err := files.Readdirnames(0)
	if err != nil {
		fmt.Println(err)
		return
	}
	//go build excel_to_cx.go
	fmt.Printf("----------*.xlsx生成golang配置规则--------------------\n")
	fmt.Printf("--第一行 字段属性为 默认空:客户端和服务端使用;c:只有客户端用;s:只有服务端使用;\n")
	fmt.Printf("--第二行 字段属性名字 如果为空字符串这个列将不生成配置\n")
	fmt.Printf("--第三行 字段类型 如果为空 将默认为int,其它类型有 string,float\n")
	fmt.Printf("--第四行 字段介绍名称\n")
	fmt.Printf("--第五行 字段属性使用介绍\n")
	fmt.Printf("--第六行 配置第一行数据开始\n")
	fmt.Printf("added by yh @ 2023/6/25 17:35 408309839@qq.com \n")
	fmt.Printf("\n")
	if m.CheckToTime() {
		fmt.Printf("--少年过期不给玩了,联系缴费接着耍\n")
		m.Hang()
		return
	}
	for _, fileName := range fileNames {
		if filepath.Ext(fileName) == ".xlsx" {
			filePath := filepath.Join(dirPath, fileName)
			t := &ExcelToGo{}
			t.Output = "./GoConfig" //./Cx_output
			t.OpenExcelFile(fileName, filePath)
		}
	}
	fmt.Printf("\n")
	fmt.Printf("----------生成所有C#配置完成---------------------\n")
	//Hang()
}

type ExcelToGo struct {
	FileName     string
	F            *excelize.File
	ExcelPath    string
	file_content string
	Output       string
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
	sheetlist := f.GetSheetMap()
	// := &ExcelToCsharp{}
	t.FileName = strings.Replace(fileName, ".xlsx", "", -1)

	t.F = f
	t.ExcelPath = filePath
	t.file_content = ""
	t.DoCsharpTable(f, sheetlist)
	t.SaveCsharpFile()
}

func (t *ExcelToGo) DoCsharpTable(f *excelize.File, sheetlist map[int]string) {
	str, err := sys_json.MarshalToString(sheetlist)
	if err != nil {
		fmt.Println(err)
		return
	}
	t.WLine(str)
}

func (t *ExcelToGo) SaveCsharpFile() {

}

func (t *ExcelToGo) WLine(str string) {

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

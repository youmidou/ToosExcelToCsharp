package cfg
/**
由 cfgchesss.xlsx excel文件生成 ...
author:yh 
*/
type cfgchesss struct{
Chesss map[string]*cfgchesss_Chesss_Item
}
type cfgchesss_Chesss_Item struct {
   /** ID:1~999999 */
	Id int32 
   /** 棋盘配置 */
	Chessbord int32 
   /** 棋子配置 */
	Chesscofig string 
}
func (t *cfgchesss_Chesss_Item) Init(Id int32,Chessbord int32,Chesscofig string) {
	  t.Id = Id
	  t.Chessbord = Chessbord
	  t.Chesscofig = Chesscofig
	}


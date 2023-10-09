package ExcelConfig
/**
由 cfg_chesss.xlsx excel文件生成 ...
author:yh 
*/
type cfg_chesss struct{
	chesss map[string]*cfg_chesss_chesss_Item
}
type cfg_chesss_chesss_Item struct {
   /** ID:1~999999 */
	id string 
   /** 棋盘配置 */
	chessbord int32 
   /** 棋子配置 */
	chesscofig string[] 
}
func (t *cfg_chesss_chesss_Item) Init(id string,chessbord int32,chesscofig string[]) {
	  t.id = id
	  t.chessbord = chessbord
	  t.chesscofig = chesscofig
	}


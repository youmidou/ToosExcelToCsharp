package cfg_go
/**
由 Cfg_Chesss.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Chesss struct{
	Chesss map[string]*Cfg_Chesss_Chesss_Item
}
type Cfg_Chesss_Chesss_Item struct {
   /** ID:1~999999 */
	Id int32 `json:"Id"`
   /** 棋盘配置 */
	Chessbord int32 `json:"Chessbord"`
   /** 棋子配置 */
	Chesscofig string `json:"Chesscofig"`
}
func (t *Cfg_Chesss_Chesss_Item) Init(Id int32,Chessbord int32,Chesscofig string) {
	  t.Id = Id
	  t.Chessbord = Chessbord
	  t.Chesscofig = Chesscofig
	}
func (t *Cfg_Chesss_Chesss_Item) Clone() *Cfg_Chesss_Chesss_Item {
	return &Cfg_Chesss_Chesss_Item{
		Id:t.Id,
		Chessbord:t.Chessbord,
		Chesscofig:t.Chesscofig,
	}
}


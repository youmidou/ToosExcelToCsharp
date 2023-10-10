package cfg
/**
由 cfg_chesss.xlsx excel文件生成 ...
author:yh 
*/
type cfg_chesss struct{
	Chesss map[string]*cfg_chesss_Chesss_Item
}
type cfg_chesss_Chesss_Item struct {
   /** ID:1~999999 */
	Id int32 `json:"Id"`
   /** 棋盘配置 */
	Chessbord int32 `json:"Chessbord"`
   /** 棋子配置 */
	Chesscofig string `json:"Chesscofig"`
}
func (t *cfg_chesss_Chesss_Item) Init(Id int32,Chessbord int32,Chesscofig string) {
	  t.Id = Id
	  t.Chessbord = Chessbord
	  t.Chesscofig = Chesscofig
	}
func (t *cfg_chesss_Chesss_Item) Clone() *cfg_chesss_Chesss_Item {
	return &cfg_chesss_Chesss_Item{
		Id:t.Id,
		Chessbord:t.Chessbord,
		Chesscofig:t.Chesscofig,
	}
}


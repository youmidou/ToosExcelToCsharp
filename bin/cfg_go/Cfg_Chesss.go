package cfg_go
/**
由 Cfg_Chesss.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Chesss struct{
	Chesss map[int32]*Cfg_Chesss_Chesss_Item
}
type Cfg_Chesss_Chesss_Item struct {
   /** ID:1~999999 */
	Id int32 `json:"Id"`
   /** 棋盘配置 */
	ChessBord int32 `json:"ChessBord"`
   /** 棋子配置(坐标位置，棋子类型，颜色ID) */
	ChessCofig string `json:"ChessCofig"`
}
func (t *Cfg_Chesss_Chesss_Item) Init(Id int32,ChessBord int32,ChessCofig string) {
	  t.Id = Id
	  t.ChessBord = ChessBord
	  t.ChessCofig = ChessCofig
	}
func (t *Cfg_Chesss_Chesss_Item) Clone() *Cfg_Chesss_Chesss_Item {
	return &Cfg_Chesss_Chesss_Item{
		Id:t.Id,
		ChessBord:t.ChessBord,
		ChessCofig:t.ChessCofig,
	}
}


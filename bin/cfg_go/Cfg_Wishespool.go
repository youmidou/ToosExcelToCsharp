package cfg_go
/**
由 Cfg_Wishespool.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Wishespool struct{
	Wishespool map[string]*Cfg_Wishespool_Wishespool_Item
}
type Cfg_Wishespool_Wishespool_Item struct {
   /** 主键id */
	Id int32 `json:"Id"`
   /** 英雄等级 */
	Level int32 `json:"Level"`
   /** 祝福类型 */
	SType int32 `json:"SType"`
   /** 祝福池 */
	Pool string `json:"Pool"`
}
func (t *Cfg_Wishespool_Wishespool_Item) Init(Id int32,Level int32,SType int32,Pool string) {
	  t.Id = Id
	  t.Level = Level
	  t.SType = SType
	  t.Pool = Pool
	}
func (t *Cfg_Wishespool_Wishespool_Item) Clone() *Cfg_Wishespool_Wishespool_Item {
	return &Cfg_Wishespool_Wishespool_Item{
		Id:t.Id,
		Level:t.Level,
		SType:t.SType,
		Pool:t.Pool,
	}
}


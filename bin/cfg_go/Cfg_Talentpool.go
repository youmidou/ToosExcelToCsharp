package cfg_go
/**
由 Cfg_Talentpool.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Talentpool struct{
	Talentpool map[int32]*Cfg_Talentpool_Talentpool_Item
}
type Cfg_Talentpool_Talentpool_Item struct {
   /** 主键id */
	Id int32 `json:"Id"`
   /** 英雄等级 */
	Level int32 `json:"Level"`
   /** 天赋类型(1爱神，2智慧之神，3风暴之神，4诡计之神
) */
	SType int32 `json:"SType"`
   /** 天赋池(天赋id，权重;) */
	Pool string `json:"Pool"`
}
func (t *Cfg_Talentpool_Talentpool_Item) Init(Id int32,Level int32,SType int32,Pool string) {
	  t.Id = Id
	  t.Level = Level
	  t.SType = SType
	  t.Pool = Pool
	}
func (t *Cfg_Talentpool_Talentpool_Item) Clone() *Cfg_Talentpool_Talentpool_Item {
	return &Cfg_Talentpool_Talentpool_Item{
		Id:t.Id,
		Level:t.Level,
		SType:t.SType,
		Pool:t.Pool,
	}
}


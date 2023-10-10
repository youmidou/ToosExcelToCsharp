package cfg_go
/**
由 Cfg_Talentpool.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Talentpool struct{
	Talentpool map[string]*Cfg_Talentpool_Talentpool_Item
}
type Cfg_Talentpool_Talentpool_Item struct {
   /** 主键id */
	Id int32 `json:"Id"`
   /** 英雄等级 */
	Level int32 `json:"Level"`
   /** 天赋类型 */
	TalentType int32 `json:"TalentType"`
   /** 天赋池 */
	TalentPool string `json:"TalentPool"`
}
func (t *Cfg_Talentpool_Talentpool_Item) Init(Id int32,Level int32,TalentType int32,TalentPool string) {
	  t.Id = Id
	  t.Level = Level
	  t.TalentType = TalentType
	  t.TalentPool = TalentPool
	}
func (t *Cfg_Talentpool_Talentpool_Item) Clone() *Cfg_Talentpool_Talentpool_Item {
	return &Cfg_Talentpool_Talentpool_Item{
		Id:t.Id,
		Level:t.Level,
		TalentType:t.TalentType,
		TalentPool:t.TalentPool,
	}
}


package ExcelConfig
/**
由 cfg_talentpool.xlsx excel文件生成 ...
author:yh 
*/
type cfg_talentpool struct{
Talentpool map[string]*cfg_talentpool_Talentpool_Item
}
type cfg_talentpool_Talentpool_Item struct {
   /** 主键id */
	Id int32 
   /** 英雄等级 */
	Level int32 
   /** 天赋类型 */
	TalentType int32 
   /** 天赋池 */
	TalentPool string 
}
func (t *cfg_talentpool_Talentpool_Item) Init(Id int32,Level int32,TalentType int32,TalentPool string) {
	  t.Id = Id
	  t.Level = Level
	  t.TalentType = TalentType
	  t.TalentPool = TalentPool
	}


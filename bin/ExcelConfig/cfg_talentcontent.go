package ExcelConfig
/**
由 cfg_talentcontent.xlsx excel文件生成 ...
author:yh 
*/
type cfg_talentcontent struct{
Talentcontent map[string]*cfg_talentcontent_Talentcontent_Item
}
type cfg_talentcontent_Talentcontent_Item struct {
   /** 主键 */
	Id int32 
   /** 类型id */
	TalentType int32 
   /** 触发方式 */
	Trigger int32 
   /** 天赋目标 */
	Target int32 
   /** 属性改变 */
	PropertyChange int32 
   /** 增加buff */
	Buff int32 
}
func (t *cfg_talentcontent_Talentcontent_Item) Init(Id int32,TalentType int32,Trigger int32,Target int32,PropertyChange int32,Buff int32) {
	  t.Id = Id
	  t.TalentType = TalentType
	  t.Trigger = Trigger
	  t.Target = Target
	  t.PropertyChange = PropertyChange
	  t.Buff = Buff
	}


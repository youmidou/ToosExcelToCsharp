package ExcelConfig
/**
由 cfg_talentcontent.xlsx excel文件生成 ...
author:yh 
*/
type cfg_talentcontent struct{
	talentcontent map[string]*cfg_talentcontent_talentcontent_Item
}
type cfg_talentcontent_talentcontent_Item struct {
   /** 主键 */
	id int32 
   /** 类型id */
	talenttemp int32 
   /** 触发方式 */
	basetrigger int32 
   /** 天赋目标 */
	target int32 
   /** 属性改变 */
	propertychange int32 
   /** 增加buff */
	addbuff int32 
}
func (t *cfg_talentcontent_talentcontent_Item) Init(id int32,talenttemp int32,basetrigger int32,target int32,propertychange int32,addbuff int32) {
	  t.id = id
	  t.talenttemp = talenttemp
	  t.basetrigger = basetrigger
	  t.target = target
	  t.propertychange = propertychange
	  t.addbuff = addbuff
	}


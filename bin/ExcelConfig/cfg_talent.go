package ExcelConfig
/**
由 cfg_talent.xlsx excel文件生成 ...
author:yh 
*/
type cfg_talent struct{
	talent map[string]*cfg_talent_talent_Item
}
type cfg_talent_talent_Item struct {
   /** ID:1~999999 */
	id int32 
   /** 文本id */
	nameid int32 
   /** 描述id */
	descriptionid int32 
   /** 类型 */
	talenttype int32 
   /** 图标 */
	talenticon string 
   /** 边框 */
	frame string 
   /** 是否可重复 */
	repeat int32 
   /** 天赋效果 */
	talentcontent int32 
}
func (t *cfg_talent_talent_Item) Init(id int32,nameid int32,descriptionid int32,talenttype int32,talenticon string,frame string,repeat int32,talentcontent int32) {
	  t.id = id
	  t.nameid = nameid
	  t.descriptionid = descriptionid
	  t.talenttype = talenttype
	  t.talenticon = talenticon
	  t.frame = frame
	  t.repeat = repeat
	  t.talentcontent = talentcontent
	}


package cfg
/**
由 Cfg_talent.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_talent struct{
Talent map[string]*Cfg_talent_Talent_Item
}
type Cfg_talent_Talent_Item struct {
   /** ID:1~999999 */
	Id int32 
   /** 文本id */
	Nameid int32 
   /** 描述id */
	Descriptionid int32 
   /** 类型 */
	Talenttype int32 
   /** 图标 */
	Talenticon string 
   /** 边框 */
	Frame string 
   /** 是否可重复 */
	Repeat int32 
   /** 天赋效果 */
	Talentcontent int32 
}
func (t *Cfg_talent_Talent_Item) Init(Id int32,Nameid int32,Descriptionid int32,Talenttype int32,Talenticon string,Frame string,Repeat int32,Talentcontent int32) {
	  t.Id = Id
	  t.Nameid = Nameid
	  t.Descriptionid = Descriptionid
	  t.Talenttype = Talenttype
	  t.Talenticon = Talenticon
	  t.Frame = Frame
	  t.Repeat = Repeat
	  t.Talentcontent = Talentcontent
	}


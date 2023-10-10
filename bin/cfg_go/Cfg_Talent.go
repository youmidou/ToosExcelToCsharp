package cfg_go
/**
由 Cfg_Talent.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Talent struct{
	Talent map[string]*Cfg_Talent_Talent_Item
	Talentcontent map[string]*Cfg_Talent_Talentcontent_Item
}
type Cfg_Talent_Talentcontent_Item struct {
   /** 主键 */
	Id int32 `json:"Id"`
   /** 类型id */
	TalentType int32 `json:"TalentType"`
   /** 触发方式 */
	Trigger int32 `json:"Trigger"`
   /** 天赋目标 */
	Target int32 `json:"Target"`
   /** 属性改变 */
	PropertyChange int32 `json:"PropertyChange"`
   /** 增加buff */
	Buff int32 `json:"Buff"`
}
func (t *Cfg_Talent_Talentcontent_Item) Init(Id int32,TalentType int32,Trigger int32,Target int32,PropertyChange int32,Buff int32) {
	  t.Id = Id
	  t.TalentType = TalentType
	  t.Trigger = Trigger
	  t.Target = Target
	  t.PropertyChange = PropertyChange
	  t.Buff = Buff
	}
func (t *Cfg_Talent_Talentcontent_Item) Clone() *Cfg_Talent_Talentcontent_Item {
	return &Cfg_Talent_Talentcontent_Item{
		Id:t.Id,
		TalentType:t.TalentType,
		Trigger:t.Trigger,
		Target:t.Target,
		PropertyChange:t.PropertyChange,
		Buff:t.Buff,
	}
}

type Cfg_Talent_Talent_Item struct {
   /** ID:1~999999 */
	Id int32 `json:"Id"`
   /** 文本id */
	Nameid int32 `json:"Nameid"`
   /** 描述id */
	Descriptionid int32 `json:"Descriptionid"`
   /** 类型 */
	Talenttype int32 `json:"Talenttype"`
   /** 图标 */
	Talenticon string `json:"Talenticon"`
   /** 边框 */
	Frame string `json:"Frame"`
   /** 是否可重复 */
	Repeat int32 `json:"Repeat"`
   /** 天赋效果 */
	Talentcontent int32 `json:"Talentcontent"`
}
func (t *Cfg_Talent_Talent_Item) Init(Id int32,Nameid int32,Descriptionid int32,Talenttype int32,Talenticon string,Frame string,Repeat int32,Talentcontent int32) {
	  t.Id = Id
	  t.Nameid = Nameid
	  t.Descriptionid = Descriptionid
	  t.Talenttype = Talenttype
	  t.Talenticon = Talenticon
	  t.Frame = Frame
	  t.Repeat = Repeat
	  t.Talentcontent = Talentcontent
	}
func (t *Cfg_Talent_Talent_Item) Clone() *Cfg_Talent_Talent_Item {
	return &Cfg_Talent_Talent_Item{
		Id:t.Id,
		Nameid:t.Nameid,
		Descriptionid:t.Descriptionid,
		Talenttype:t.Talenttype,
		Talenticon:t.Talenticon,
		Frame:t.Frame,
		Repeat:t.Repeat,
		Talentcontent:t.Talentcontent,
	}
}


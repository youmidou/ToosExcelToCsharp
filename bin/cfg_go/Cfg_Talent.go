package cfg_go
/**
由 Cfg_Talent.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Talent struct{
	Talent map[int32]*Cfg_Talent_Talent_Item
	Talentcontent map[int32]*Cfg_Talent_Talentcontent_Item
}
type Cfg_Talent_Talent_Item struct {
   /** ID:1~999999 */
	Id int32 `json:"Id"`
   /** 天赋名称 */
	Nameid string `json:"Nameid"`
   /** 描述 */
	DesId string `json:"DesId"`
   /** 类型(1爱神，2智慧之神，3风暴之神，4诡计之神
) */
	TalentType int32 `json:"TalentType"`
   /** 图标 */
	TalentIcon string `json:"TalentIcon"`
   /** 边框 */
	Frame string `json:"Frame"`
   /** 是否可重复(0不可以，1可以
) */
	Repeat int32 `json:"Repeat"`
   /** 天赋效果(Talentcontent的ID) */
	TalentContent int32 `json:"TalentContent"`
}
func (t *Cfg_Talent_Talent_Item) Init(Id int32,Nameid string,DesId string,TalentType int32,TalentIcon string,Frame string,Repeat int32,TalentContent int32) {
	  t.Id = Id
	  t.Nameid = Nameid
	  t.DesId = DesId
	  t.TalentType = TalentType
	  t.TalentIcon = TalentIcon
	  t.Frame = Frame
	  t.Repeat = Repeat
	  t.TalentContent = TalentContent
	}
func (t *Cfg_Talent_Talent_Item) Clone() *Cfg_Talent_Talent_Item {
	return &Cfg_Talent_Talent_Item{
		Id:t.Id,
		Nameid:t.Nameid,
		DesId:t.DesId,
		TalentType:t.TalentType,
		TalentIcon:t.TalentIcon,
		Frame:t.Frame,
		Repeat:t.Repeat,
		TalentContent:t.TalentContent,
	}
}

type Cfg_Talent_Talentcontent_Item struct {
   /** 主键 */
	Id int32 `json:"Id"`
   /** 类型id */
	TalentType int32 `json:"TalentType"`
   /** 触发方式 */
	Trigger int32 `json:"Trigger"`
   /** 目标 */
	Target int32 `json:"Target"`
   /** 目标值 */
	Value int32 `json:"Value"`
   /** 属性改变 */
	PropertyChange int32 `json:"PropertyChange"`
   /** 增加buff */
	Buff int32 `json:"Buff"`
}
func (t *Cfg_Talent_Talentcontent_Item) Init(Id int32,TalentType int32,Trigger int32,Target int32,Value int32,PropertyChange int32,Buff int32) {
	  t.Id = Id
	  t.TalentType = TalentType
	  t.Trigger = Trigger
	  t.Target = Target
	  t.Value = Value
	  t.PropertyChange = PropertyChange
	  t.Buff = Buff
	}
func (t *Cfg_Talent_Talentcontent_Item) Clone() *Cfg_Talent_Talentcontent_Item {
	return &Cfg_Talent_Talentcontent_Item{
		Id:t.Id,
		TalentType:t.TalentType,
		Trigger:t.Trigger,
		Target:t.Target,
		Value:t.Value,
		PropertyChange:t.PropertyChange,
		Buff:t.Buff,
	}
}


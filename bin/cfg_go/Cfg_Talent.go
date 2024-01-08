package cfg_go
/**
由 Cfg_Talent.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Talent struct{
	Talent map[int32]*Cfg_Talent_Talent_Item
	TalentContent map[int32]*Cfg_Talent_TalentContent_Item
}
type Cfg_Talent_Talent_Item struct {
   /** ID:1~999999 */
	Id int32 `json:"Id"`
   /** 天赋名称 */
	Name string `json:"Name"`
   /** 描述 */
	DesId string `json:"DesId"`
   /** 类型(1爱神，2智慧之神，3风暴之神，4诡计之神
) */
	TalentType int32 `json:"TalentType"`
   /** 售价 */
	Price int32 `json:"Price"`
   /** 图标 */
	TalentIcon string `json:"TalentIcon"`
   /** 边框 */
	Frame string `json:"Frame"`
   /** 是否可重复筛选(0不可以，1可以) */
	Repeat int32 `json:"Repeat"`
   /** 天赋效果(Talentcontent的ID) */
	TalentContent int32 `json:"TalentContent"`
}
func (t *Cfg_Talent_Talent_Item) Init(Id int32,Name string,DesId string,TalentType int32,Price int32,TalentIcon string,Frame string,Repeat int32,TalentContent int32) {
	  t.Id = Id
	  t.Name = Name
	  t.DesId = DesId
	  t.TalentType = TalentType
	  t.Price = Price
	  t.TalentIcon = TalentIcon
	  t.Frame = Frame
	  t.Repeat = Repeat
	  t.TalentContent = TalentContent
	}
func (t *Cfg_Talent_Talent_Item) Clone() *Cfg_Talent_Talent_Item {
	return &Cfg_Talent_Talent_Item{
		Id:t.Id,
		Name:t.Name,
		DesId:t.DesId,
		TalentType:t.TalentType,
		Price:t.Price,
		TalentIcon:t.TalentIcon,
		Frame:t.Frame,
		Repeat:t.Repeat,
		TalentContent:t.TalentContent,
	}
}

type Cfg_Talent_TalentContent_Item struct {
   /** 主键 */
	Id int32 `json:"Id"`
   /** 类型id */
	TalentType int32 `json:"TalentType"`
   /** 触发方式 */
	Trigger int32 `json:"Trigger"`
   /** 目标 */
	Target int32 `json:"Target"`
   /** 参数类型 */
	ValueType int32 `json:"ValueType"`
   /** 目标值 */
	ConditionValue int32 `json:"ConditionValue"`
   /** 扩展目标值 */
	ConditionValues string `json:"ConditionValues"`
   /** 生效值 */
	EffectValue int32 `json:"EffectValue"`
   /** 生成道具 */
	Prop int32 `json:"Prop"`
}
func (t *Cfg_Talent_TalentContent_Item) Init(Id int32,TalentType int32,Trigger int32,Target int32,ValueType int32,ConditionValue int32,ConditionValues string,EffectValue int32,Prop int32) {
	  t.Id = Id
	  t.TalentType = TalentType
	  t.Trigger = Trigger
	  t.Target = Target
	  t.ValueType = ValueType
	  t.ConditionValue = ConditionValue
	  t.ConditionValues = ConditionValues
	  t.EffectValue = EffectValue
	  t.Prop = Prop
	}
func (t *Cfg_Talent_TalentContent_Item) Clone() *Cfg_Talent_TalentContent_Item {
	return &Cfg_Talent_TalentContent_Item{
		Id:t.Id,
		TalentType:t.TalentType,
		Trigger:t.Trigger,
		Target:t.Target,
		ValueType:t.ValueType,
		ConditionValue:t.ConditionValue,
		ConditionValues:t.ConditionValues,
		EffectValue:t.EffectValue,
		Prop:t.Prop,
	}
}


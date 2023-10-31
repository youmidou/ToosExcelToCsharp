package cfg_go
/**
由 Cfg_Roles.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Roles struct{
	Role map[string]*Cfg_Roles_Role_Item
}
type Cfg_Roles_Role_Item struct {
   /** 主键 */
	Id int32 `json:"Id"`
   /** 角色资源 */
	Prefab int32 `json:"Prefab"`
   /** 展示模型 */
	Show string `json:"Show"`
   /** 角色初始等级 */
	Level int32 `json:"Level"`
   /** 名称 */
	Name string `json:"Name"`
   /** 头像 */
	Head string `json:"Head"`
   /** 角色品质 */
	Quality int32 `json:"Quality"`
   /** 角色属性 */
	Property string `json:"Property"`
   /** 英雄出场特效 */
	BuildEffect string `json:"BuildEffect"`
   /** 角色类型 */
	Roletype int32 `json:"Roletype"`
   /** 角色伤害检测范围 */
	Detect string `json:"Detect"`
   /** 主动技能 */
	Skill string `json:"Skill"`
   /** 攻击表情 */
	Atkexpress string `json:"Atkexpress"`
   /** 受击表情 */
	Hitexpress string `json:"Hitexpress"`
   /** 血条闪烁血量值 */
	Flickehp string `json:"Flickehp"`
   /** 购买角色花费金币数 */
	Buy int32 `json:"Buy"`
   /** 角色激活奖杯数量 */
	Activation int32 `json:"Activation"`
}
func (t *Cfg_Roles_Role_Item) Init(Id int32,Prefab int32,Show string,Level int32,Name string,Head string,Quality int32,Property string,BuildEffect string,Roletype int32,Detect string,Skill string,Atkexpress string,Hitexpress string,Flickehp string,Buy int32,Activation int32) {
	  t.Id = Id
	  t.Prefab = Prefab
	  t.Show = Show
	  t.Level = Level
	  t.Name = Name
	  t.Head = Head
	  t.Quality = Quality
	  t.Property = Property
	  t.BuildEffect = BuildEffect
	  t.Roletype = Roletype
	  t.Detect = Detect
	  t.Skill = Skill
	  t.Atkexpress = Atkexpress
	  t.Hitexpress = Hitexpress
	  t.Flickehp = Flickehp
	  t.Buy = Buy
	  t.Activation = Activation
	}
func (t *Cfg_Roles_Role_Item) Clone() *Cfg_Roles_Role_Item {
	return &Cfg_Roles_Role_Item{
		Id:t.Id,
		Prefab:t.Prefab,
		Show:t.Show,
		Level:t.Level,
		Name:t.Name,
		Head:t.Head,
		Quality:t.Quality,
		Property:t.Property,
		BuildEffect:t.BuildEffect,
		Roletype:t.Roletype,
		Detect:t.Detect,
		Skill:t.Skill,
		Atkexpress:t.Atkexpress,
		Hitexpress:t.Hitexpress,
		Flickehp:t.Flickehp,
		Buy:t.Buy,
		Activation:t.Activation,
	}
}


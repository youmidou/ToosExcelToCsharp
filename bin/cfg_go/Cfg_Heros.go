package cfg_go
/**
由 Cfg_Heros.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Heros struct{
	Heros map[string]*Cfg_Heros_Heros_Item
}
type Cfg_Heros_Heros_Item struct {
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
   /** 初始血量 */
	Hp int32 `json:"Hp"`
   /** 最大血量 */
	MaxHp int32 `json:"MaxHp"`
   /** 攻击 */
	Atk int32 `json:"Atk"`
   /** 初始步数 */
	Step int32 `json:"Step"`
   /** 步数恢复时间 */
	RecoveryTime int32 `json:"RecoveryTime"`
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
func (t *Cfg_Heros_Heros_Item) Init(Id int32,Prefab int32,Show string,Level int32,Name string,Head string,Quality int32,Hp int32,MaxHp int32,Atk int32,Step int32,RecoveryTime int32,BuildEffect string,Roletype int32,Detect string,Skill string,Atkexpress string,Hitexpress string,Flickehp string,Buy int32,Activation int32) {
	  t.Id = Id
	  t.Prefab = Prefab
	  t.Show = Show
	  t.Level = Level
	  t.Name = Name
	  t.Head = Head
	  t.Quality = Quality
	  t.Hp = Hp
	  t.MaxHp = MaxHp
	  t.Atk = Atk
	  t.Step = Step
	  t.RecoveryTime = RecoveryTime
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
func (t *Cfg_Heros_Heros_Item) Clone() *Cfg_Heros_Heros_Item {
	return &Cfg_Heros_Heros_Item{
		Id:t.Id,
		Prefab:t.Prefab,
		Show:t.Show,
		Level:t.Level,
		Name:t.Name,
		Head:t.Head,
		Quality:t.Quality,
		Hp:t.Hp,
		MaxHp:t.MaxHp,
		Atk:t.Atk,
		Step:t.Step,
		RecoveryTime:t.RecoveryTime,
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


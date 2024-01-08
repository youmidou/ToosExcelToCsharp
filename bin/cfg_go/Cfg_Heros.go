package cfg_go
/**
由 Cfg_Heros.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Heros struct{
	Heros map[int32]*Cfg_Heros_Heros_Item
}
type Cfg_Heros_Heros_Item struct {
   /** 主键 */
	Id int32 `json:"Id"`
   /** 角色资源 */
	Prefab int32 `json:"Prefab"`
   /** 展示模型 */
	Show string `json:"Show"`
   /** 初始等级 */
	Level int32 `json:"Level"`
   /** 名称 */
	Name string `json:"Name"`
   /** 头像 */
	Head string `json:"Head"`
   /** 角色品质
(注释：1、绿，2、蓝，3、紫，4、橙，5、红） */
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
	BuildEffect int32 `json:"BuildEffect"`
   /** 英雄类型
(注释：0：地面
1：空中
） */
	HeroType int32 `json:"HeroType"`
   /** 角色伤害检测范围 */
	Detect string `json:"Detect"`
   /** 棋盘大招 */
	EliSkills int32 `json:"EliSkills"`
   /** 英雄技能 */
	HeroSkill string `json:"HeroSkill"`
   /** 特殊消除技能 */
	ElimeSkill string `json:"ElimeSkill"`
   /** 攻击表情 */
	AtkExpress string `json:"AtkExpress"`
   /** 受击表情 */
	HitExpress string `json:"HitExpress"`
   /** 血条闪烁血量值 */
	FlickeHp string `json:"FlickeHp"`
   /** 购买角色花费金币数 */
	BuyUseNum int32 `json:"BuyUseNum"`
   /** 角色使用条件 */
	Activation int32 `json:"Activation"`
   /** 默认使用次数 */
	UseNum int32 `json:"UseNum"`
}
func (t *Cfg_Heros_Heros_Item) Init(Id int32,Prefab int32,Show string,Level int32,Name string,Head string,Quality int32,Hp int32,MaxHp int32,Atk int32,Step int32,RecoveryTime int32,BuildEffect int32,HeroType int32,Detect string,EliSkills int32,HeroSkill string,ElimeSkill string,AtkExpress string,HitExpress string,FlickeHp string,BuyUseNum int32,Activation int32,UseNum int32) {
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
	  t.HeroType = HeroType
	  t.Detect = Detect
	  t.EliSkills = EliSkills
	  t.HeroSkill = HeroSkill
	  t.ElimeSkill = ElimeSkill
	  t.AtkExpress = AtkExpress
	  t.HitExpress = HitExpress
	  t.FlickeHp = FlickeHp
	  t.BuyUseNum = BuyUseNum
	  t.Activation = Activation
	  t.UseNum = UseNum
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
		HeroType:t.HeroType,
		Detect:t.Detect,
		EliSkills:t.EliSkills,
		HeroSkill:t.HeroSkill,
		ElimeSkill:t.ElimeSkill,
		AtkExpress:t.AtkExpress,
		HitExpress:t.HitExpress,
		FlickeHp:t.FlickeHp,
		BuyUseNum:t.BuyUseNum,
		Activation:t.Activation,
		UseNum:t.UseNum,
	}
}


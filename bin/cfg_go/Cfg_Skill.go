package cfg_go
/**
由 Cfg_Skill.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Skill struct{
	Skill map[string]*Cfg_Skill_Skill_Item
	Skilleffect map[string]*Cfg_Skill_Skilleffect_Item
}
type Cfg_Skill_Skill_Item struct {
   /** 主键id */
	Id int32 `json:"Id"`
   /** 技能名称 */
	Skillname string `json:"Skillname"`
   /** 技能图标 */
	SkillIcon string `json:"SkillIcon"`
   /** 技能动作 */
	Skillaction string `json:"Skillaction"`
   /** 攻击距离 */
	Atkrange int32 `json:"Atkrange"`
   /** 技能CD */
	Skill int32 `json:"Skill"`
   /** 攻击目标 */
	Target int32 `json:"Target"`
   /** 攻击范围 */
	Range int32 `json:"Range"`
   /** 是否有子弹 */
	Bullet int32 `json:"Bullet"`
   /** 子弹预制件 */
	Prefab string `json:"Prefab"`
   /** 子弹移动速度 */
	Speed int32 `json:"Speed"`
   /** 动作持续时间 */
	Actiontime int32 `json:"Actiontime"`
   /** 技能释放特效 */
	FreeEffect string `json:"FreeEffect"`
   /** 技能释放是否播放动画 */
	IsPlay int32 `json:"IsPlay"`
   /** 动画资源 */
	Action string `json:"Action"`
   /** 技能效果 */
	Effect int32 `json:"Effect"`
}
func (t *Cfg_Skill_Skill_Item) Init(Id int32,Skillname string,SkillIcon string,Skillaction string,Atkrange int32,Skill int32,Target int32,Range int32,Bullet int32,Prefab string,Speed int32,Actiontime int32,FreeEffect string,IsPlay int32,Action string,Effect int32) {
	  t.Id = Id
	  t.Skillname = Skillname
	  t.SkillIcon = SkillIcon
	  t.Skillaction = Skillaction
	  t.Atkrange = Atkrange
	  t.Skill = Skill
	  t.Target = Target
	  t.Range = Range
	  t.Bullet = Bullet
	  t.Prefab = Prefab
	  t.Speed = Speed
	  t.Actiontime = Actiontime
	  t.FreeEffect = FreeEffect
	  t.IsPlay = IsPlay
	  t.Action = Action
	  t.Effect = Effect
	}
func (t *Cfg_Skill_Skill_Item) Clone() *Cfg_Skill_Skill_Item {
	return &Cfg_Skill_Skill_Item{
		Id:t.Id,
		Skillname:t.Skillname,
		SkillIcon:t.SkillIcon,
		Skillaction:t.Skillaction,
		Atkrange:t.Atkrange,
		Skill:t.Skill,
		Target:t.Target,
		Range:t.Range,
		Bullet:t.Bullet,
		Prefab:t.Prefab,
		Speed:t.Speed,
		Actiontime:t.Actiontime,
		FreeEffect:t.FreeEffect,
		IsPlay:t.IsPlay,
		Action:t.Action,
		Effect:t.Effect,
	}
}

type Cfg_Skill_Skilleffect_Item struct {
   /** 主键 */
	Id int32 `json:"Id"`
   /** 效果目标 */
	Target int32 `json:"Target"`
   /** 效果类型 */
	EffectType int32 `json:"EffectType"`
   /** 具体数值 */
	Value int32 `json:"Value"`
   /** 受击特效 */
	HitEffect string `json:"HitEffect"`
   /** 受击挂点 */
	HitPoint int32 `json:"HitPoint"`
   /** 受击音效 */
	Hitsound string `json:"Hitsound"`
}
func (t *Cfg_Skill_Skilleffect_Item) Init(Id int32,Target int32,EffectType int32,Value int32,HitEffect string,HitPoint int32,Hitsound string) {
	  t.Id = Id
	  t.Target = Target
	  t.EffectType = EffectType
	  t.Value = Value
	  t.HitEffect = HitEffect
	  t.HitPoint = HitPoint
	  t.Hitsound = Hitsound
	}
func (t *Cfg_Skill_Skilleffect_Item) Clone() *Cfg_Skill_Skilleffect_Item {
	return &Cfg_Skill_Skilleffect_Item{
		Id:t.Id,
		Target:t.Target,
		EffectType:t.EffectType,
		Value:t.Value,
		HitEffect:t.HitEffect,
		HitPoint:t.HitPoint,
		Hitsound:t.Hitsound,
	}
}


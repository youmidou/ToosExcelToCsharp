package ExcelConfig
/**
由 cfg_skill.xlsx excel文件生成 ...
author:yh 
*/
type cfg_skill struct{
Skill map[string]*cfg_skill_Skill_Item
Skilleffect map[string]*cfg_skill_Skilleffect_Item
}
type cfg_skill_Skill_Item struct {
   /** 主键id */
	Id int32 
   /** 技能名称 */
	Skillname string 
   /** 技能动作 */
	Skillaction string 
   /** 攻击距离 */
	Atkrange int32 
   /** 技能CD */
	Skill int32 
   /** 攻击目标 */
	Target int32 
   /** 攻击范围 */
	Range int32 
   /** 是否有子弹 */
	Bullet int32 
   /** 子弹预制件 */
	Prefab string 
   /** 子弹移动速度 */
	Speed int32 
   /** 动作持续时间 */
	Actiontime int32 
   /** 技能释放是否播放动画 */
	Action int32 
   /** 技能效果 */
	Effect int32 
}
func (t *cfg_skill_Skill_Item) Init(Id int32,Skillname string,Skillaction string,Atkrange int32,Skill int32,Target int32,Range int32,Bullet int32,Prefab string,Speed int32,Actiontime int32,Action int32,Effect int32) {
	  t.Id = Id
	  t.Skillname = Skillname
	  t.Skillaction = Skillaction
	  t.Atkrange = Atkrange
	  t.Skill = Skill
	  t.Target = Target
	  t.Range = Range
	  t.Bullet = Bullet
	  t.Prefab = Prefab
	  t.Speed = Speed
	  t.Actiontime = Actiontime
	  t.Action = Action
	  t.Effect = Effect
	}

type cfg_skill_Skilleffect_Item struct {
   /** 主键 */
	Id int32 
   /** 效果目标 */
	Target int32 
   /** 效果类型 */
	EffectType int32 
   /** 具体数值 */
	Value int32 
   /** 受击特效 */
	HitEffect int32 
   /** 受击挂点 */
	HitPoint int32 
   /** 受击音效 */
	Hitsound string 
}
func (t *cfg_skill_Skilleffect_Item) Init(Id int32,Target int32,EffectType int32,Value int32,HitEffect int32,HitPoint int32,Hitsound string) {
	  t.Id = Id
	  t.Target = Target
	  t.EffectType = EffectType
	  t.Value = Value
	  t.HitEffect = HitEffect
	  t.HitPoint = HitPoint
	  t.Hitsound = Hitsound
	}


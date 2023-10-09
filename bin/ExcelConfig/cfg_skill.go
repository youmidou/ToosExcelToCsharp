package ExcelConfig
/**
由 cfg_skill.xlsx excel文件生成 ...
author:yh 
*/
type cfg_skill struct{
	skill map[string]*cfg_skill_skill_Item
}
type cfg_skill struct{
	skilleffect map[string]*cfg_skill_skilleffect_Item
}
type cfg_skill_skill_Item struct {
   /** 主键id */
	id int32 
   /** 技能名称 */
	skillname string 
   /** 技能动作 */
	skillaction string 
   /** 攻击距离 */
	atkrange int32 
   /** 技能CD */
	skill int32 
   /** 攻击目标 */
	target int32 
   /** 攻击范围 */
	range int32 
   /** 是否有子弹 */
	bullet int32 
   /** 子弹预制件 */
	prefab string 
   /** 子弹移动速度 */
	speed int32 
   /** 动作持续时间 */
	actiontime int32 
   /** 技能释放是否播放动画 */
	action int32 
   /** 技能效果 */
	effect int32 
}
func (t *cfg_skill_skill_Item) Init(id int32,skillname string,skillaction string,atkrange int32,skill int32,target int32,range int32,bullet int32,prefab string,speed int32,actiontime int32,action int32,effect int32) {
	  t.id = id
	  t.skillname = skillname
	  t.skillaction = skillaction
	  t.atkrange = atkrange
	  t.skill = skill
	  t.target = target
	  t.range = range
	  t.bullet = bullet
	  t.prefab = prefab
	  t.speed = speed
	  t.actiontime = actiontime
	  t.action = action
	  t.effect = effect
	}
type cfg_skill_skilleffect_Item struct {
   /** 主键 */
	id int32 
   /** 效果目标 */
	target int32 
   /** 效果类型 */
	effecttype int32 
   /** 具体数值 */
	value int32 
   /** 受击特效 */
	defeffect int32 
   /** 受击挂点 */
	hitpoint int32 
   /** 受击音效 */
	hitsound string 
}
func (t *cfg_skill_skilleffect_Item) Init(id int32,target int32,effecttype int32,value int32,defeffect int32,hitpoint int32,hitsound string) {
	  t.id = id
	  t.target = target
	  t.effecttype = effecttype
	  t.value = value
	  t.defeffect = defeffect
	  t.hitpoint = hitpoint
	  t.hitsound = hitsound
	}


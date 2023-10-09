package ExcelConfig
/**
由 cfg_roles.xlsx excel文件生成 ...
author:yh 
*/
type cfg_roles struct{
	RoleInfo map[string]*cfg_roles_RoleInfo_Item
}
type cfg_roles_RoleInfo_Item struct {
   /** 主键 */
	id int32 
   /** 角色资源 */
	prefab int32 
   /** 展示模型 */
	show string 
   /** 角色初始等级 */
	level int32 
   /** 名称 */
	name string 
   /** 头像 */
	head string 
   /** 角色品质 */
	quality int32 
   /** 模型比列 */
	modelsize int32 
   /** 升级特效 */
	levelupeffect int32 
   /** 死亡特效 */
	dieeffect int32 
   /** 角色属性 */
	property string 
   /** 我方血条偏移(x,y) */
	bloodline string 
   /** 血条长度 */
	bloodlength string 
   /** 角色类型 */
	roletype int32 
   /** 角色伤害检测范围 */
	detect string 
   /** 主动技能 */
	skill string 
   /** 攻击表情 */
	atkexpress string 
   /** 受击表情 */
	hitexpress string 
   /** 血条闪烁血量值 */
	flickehp string 
   /** 购买角色花费金币数 */
	buy int32 
   /** 角色激活奖杯数量 */
	activation int32 
}
func (t *cfg_roles_RoleInfo_Item) Init(id int32,prefab int32,show string,level int32,name string,head string,quality int32,modelsize int32,levelupeffect int32,dieeffect int32,property string,bloodline string,bloodlength string,roletype int32,detect string,skill string,atkexpress string,hitexpress string,flickehp string,buy int32,activation int32) {
	  t.id = id
	  t.prefab = prefab
	  t.show = show
	  t.level = level
	  t.name = name
	  t.head = head
	  t.quality = quality
	  t.modelsize = modelsize
	  t.levelupeffect = levelupeffect
	  t.dieeffect = dieeffect
	  t.property = property
	  t.bloodline = bloodline
	  t.bloodlength = bloodlength
	  t.roletype = roletype
	  t.detect = detect
	  t.skill = skill
	  t.atkexpress = atkexpress
	  t.hitexpress = hitexpress
	  t.flickehp = flickehp
	  t.buy = buy
	  t.activation = activation
	}


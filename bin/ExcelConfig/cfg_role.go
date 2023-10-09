package ExcelConfig
/**
由 cfg_role.xlsx excel文件生成 ...
author:yh 
*/
type cfg_role struct{
	role map[string]*cfg_role_role_Item
}
type cfg_role_role_Item struct {
   /** 唯一ID */
	id int32 
   /** 角色资源（预制件ID） */
	prefab int32 
   /** 展示模型 */
	show int32 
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
	toletype int32 
   /** 角色伤害检测范围 */
	detect string 
   /** 主动技能 */
	skill string 
   /** 模型尺寸(缩放) */
	scale string 
   /** 攻击表情 */
	atkexpress string 
   /** 受击表情 */
	hitexpress string 
   /** 血条闪烁血量值 */
	flickehp string 
   /** 购买角色花费金币数 */
	buy string 
   /** 角色激活奖杯数量 */
	activation string 
}
func (t *cfg_role_role_Item) Init(id int32,prefab int32,show int32,level int32,name string,head string,quality int32,modelsize int32,levelupeffect int32,dieeffect int32,property string,bloodline string,bloodlength string,toletype int32,detect string,skill string,scale string,atkexpress string,hitexpress string,flickehp string,buy string,activation string) {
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
	  t.toletype = toletype
	  t.detect = detect
	  t.skill = skill
	  t.scale = scale
	  t.atkexpress = atkexpress
	  t.hitexpress = hitexpress
	  t.flickehp = flickehp
	  t.buy = buy
	  t.activation = activation
	}


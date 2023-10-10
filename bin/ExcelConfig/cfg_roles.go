package ExcelConfig
/**
由 cfg_roles.xlsx excel文件生成 ...
author:yh 
*/
type cfg_roles struct{
Role map[string]*cfg_roles_Role_Item
}
type cfg_roles_Role_Item struct {
   /** 主键 */
	Id int32 
   /** 角色资源 */
	Prefab int32 
   /** 展示模型 */
	Show string 
   /** 角色初始等级 */
	Level int32 
   /** 名称 */
	Name string 
   /** 头像 */
	Head string 
   /** 角色品质 */
	Quality int32 
   /** 模型比列 */
	Modelsize int32 
   /** 升级特效 */
	Levelupeffect int32 
   /** 死亡特效 */
	Dieeffect int32 
   /** 角色属性 */
	Property string 
   /** 我方血条偏移(x,y) */
	Bloodline string 
   /** 血条长度 */
	Bloodlength string 
   /** 角色类型 */
	Roletype int32 
   /** 角色伤害检测范围 */
	Detect string 
   /** 主动技能 */
	Skill string 
   /** 攻击表情 */
	Atkexpress string 
   /** 受击表情 */
	Hitexpress string 
   /** 血条闪烁血量值 */
	Flickehp string 
   /** 购买角色花费金币数 */
	Buy int32 
   /** 角色激活奖杯数量 */
	Activation int32 
}
func (t *cfg_roles_Role_Item) Init(Id int32,Prefab int32,Show string,Level int32,Name string,Head string,Quality int32,Modelsize int32,Levelupeffect int32,Dieeffect int32,Property string,Bloodline string,Bloodlength string,Roletype int32,Detect string,Skill string,Atkexpress string,Hitexpress string,Flickehp string,Buy int32,Activation int32) {
	  t.Id = Id
	  t.Prefab = Prefab
	  t.Show = Show
	  t.Level = Level
	  t.Name = Name
	  t.Head = Head
	  t.Quality = Quality
	  t.Modelsize = Modelsize
	  t.Levelupeffect = Levelupeffect
	  t.Dieeffect = Dieeffect
	  t.Property = Property
	  t.Bloodline = Bloodline
	  t.Bloodlength = Bloodlength
	  t.Roletype = Roletype
	  t.Detect = Detect
	  t.Skill = Skill
	  t.Atkexpress = Atkexpress
	  t.Hitexpress = Hitexpress
	  t.Flickehp = Flickehp
	  t.Buy = Buy
	  t.Activation = Activation
	}


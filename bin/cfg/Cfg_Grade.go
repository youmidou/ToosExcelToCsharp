package cfg
/**
由 Cfg_Grade.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Grade struct{
RoleInfo map[string]*Cfg_Grade_RoleInfo_Item
Grade map[string]*Cfg_Grade_Grade_Item
}
type Cfg_Grade_Grade_Item struct {
   /** 唯一值 */
	Id int32 
   /** 等级 */
	Rank int32 
   /** 积分 */
	Score int32 
   /** 池子类型：1祝福，2天赋 */
	Pondtype int32 
   /** 战斗角色模型缩放 */
	RoleScale float64 
}
func (t *Cfg_Grade_Grade_Item) Init(Id int32,Rank int32,Score int32,Pondtype int32,RoleScale float64) {
	  t.Id = Id
	  t.Rank = Rank
	  t.Score = Score
	  t.Pondtype = Pondtype
	  t.RoleScale = RoleScale
	}

type Cfg_Grade_RoleInfo_Item struct {
   /** ID:1~999999 */
	id string 
   /** 角色名 */
	name string 
   /** 模型配置路径 */
	model string 
   /** 图标名 */
	icon string 
   /** 初始血量 */
	hp string 
   /** 转身速度 */
	roundSpeed string 
   /** 行走速度 */
	walkSpeed float64 
   /** 跑步速度 */
	runSpeed string 
}
func (t *Cfg_Grade_RoleInfo_Item) Init(id string,name string,model string,icon string,hp string,roundSpeed string,walkSpeed float64,runSpeed string) {
	  t.id = id
	  t.name = name
	  t.model = model
	  t.icon = icon
	  t.hp = hp
	  t.roundSpeed = roundSpeed
	  t.walkSpeed = walkSpeed
	  t.runSpeed = runSpeed
	}


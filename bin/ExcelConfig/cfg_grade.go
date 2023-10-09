package ExcelConfig
/**
由 cfg_grade.xlsx excel文件生成 ...
author:yh 
*/
type cfg_grade struct{
	grade map[string]*cfg_grade_grade_Item
}
type cfg_grade struct{
	RoleInfo map[string]*cfg_grade_RoleInfo_Item
}
type cfg_grade_grade_Item struct {
   /** 唯一值 */
	id int32 
   /** 等级 */
	rank int32 
   /** 积分 */
	score int32 
   /** 池子类型：1祝福，2天赋 */
	type int32 
   /** 战斗角色模型缩放 */
	rolescale float64 
}
func (t *cfg_grade_grade_Item) Init(id int32,rank int32,score int32,type int32,rolescale float64) {
	  t.id = id
	  t.rank = rank
	  t.score = score
	  t.type = type
	  t.rolescale = rolescale
	}
type cfg_grade_RoleInfo_Item struct {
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
func (t *cfg_grade_RoleInfo_Item) Init(id string,name string,model string,icon string,hp string,roundSpeed string,walkSpeed float64,runSpeed string) {
	  t.id = id
	  t.name = name
	  t.model = model
	  t.icon = icon
	  t.hp = hp
	  t.roundSpeed = roundSpeed
	  t.walkSpeed = walkSpeed
	  t.runSpeed = runSpeed
	}


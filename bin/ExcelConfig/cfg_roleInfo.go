package ExcelConfig
/**
由 cfg_roleInfo.xlsx excel文件生成 ...
author:yh 
*/
type cfg_roleInfo struct{
	RoleInfo map[string]*cfg_roleInfo_RoleInfo_Item
}
type cfg_roleInfo_RoleInfo_Item struct {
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
func (t *cfg_roleInfo_RoleInfo_Item) Init(id string,name string,model string,icon string,hp string,roundSpeed string,walkSpeed float64,runSpeed string) {
	  t.id = id
	  t.name = name
	  t.model = model
	  t.icon = icon
	  t.hp = hp
	  t.roundSpeed = roundSpeed
	  t.walkSpeed = walkSpeed
	  t.runSpeed = runSpeed
	}


package cfg_go
/**
由 Cfg_RoleInfo.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_RoleInfo struct{
	RoleInfo map[string]*Cfg_RoleInfo_RoleInfo_Item
}
type Cfg_RoleInfo_RoleInfo_Item struct {
   /** ID:1~999999 */
	id string `json:"id"`
   /** 角色名 */
	name string `json:"name"`
   /** 模型配置路径 */
	model string `json:"model"`
   /** 图标名 */
	icon string `json:"icon"`
   /** 初始血量 */
	hp string `json:"hp"`
   /** 转身速度 */
	roundSpeed string `json:"roundSpeed"`
   /** 行走速度 */
	walkSpeed float64 `json:"walkSpeed"`
   /** 跑步速度 */
	runSpeed string `json:"runSpeed"`
}
func (t *Cfg_RoleInfo_RoleInfo_Item) Init(id string,name string,model string,icon string,hp string,roundSpeed string,walkSpeed float64,runSpeed string) {
	  t.id = id
	  t.name = name
	  t.model = model
	  t.icon = icon
	  t.hp = hp
	  t.roundSpeed = roundSpeed
	  t.walkSpeed = walkSpeed
	  t.runSpeed = runSpeed
	}
func (t *Cfg_RoleInfo_RoleInfo_Item) Clone() *Cfg_RoleInfo_RoleInfo_Item {
	return &Cfg_RoleInfo_RoleInfo_Item{
		id:t.id,
		name:t.name,
		model:t.model,
		icon:t.icon,
		hp:t.hp,
		roundSpeed:t.roundSpeed,
		walkSpeed:t.walkSpeed,
		runSpeed:t.runSpeed,
	}
}


package cfg_go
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
	Id int32 `json:"Id"`
   /** 等级 */
	Rank int32 `json:"Rank"`
   /** 积分 */
	Score int32 `json:"Score"`
   /** 池子类型：1祝福，2天赋 */
	Pondtype int32 `json:"Pondtype"`
   /** 战斗角色模型缩放 */
	RoleScale float64 `json:"RoleScale"`
}
func (t *Cfg_Grade_Grade_Item) Init(Id int32,Rank int32,Score int32,Pondtype int32,RoleScale float64) {
	  t.Id = Id
	  t.Rank = Rank
	  t.Score = Score
	  t.Pondtype = Pondtype
	  t.RoleScale = RoleScale
	}
func (t *Cfg_Grade_Grade_Item) Clone() *Cfg_Grade_Grade_Item {
	return &Cfg_Grade_Grade_Item{
		Id:t.Id,
		Rank:t.Rank,
		Score:t.Score,
		Pondtype:t.Pondtype,
		RoleScale:t.RoleScale,
	}
}

type Cfg_Grade_RoleInfo_Item struct {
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
func (t *Cfg_Grade_RoleInfo_Item) Clone() *Cfg_Grade_RoleInfo_Item {
	return &Cfg_Grade_RoleInfo_Item{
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


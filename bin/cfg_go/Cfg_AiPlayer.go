package cfg_go
/**
由 Cfg_AiPlayer.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_AiPlayer struct{
	AiPlayer map[int32]*Cfg_AiPlayer_AiPlayer_Item
}
type Cfg_AiPlayer_AiPlayer_Item struct {
   /** 主键 */
	Id int32 `json:"Id"`
   /** 玩家姓名 */
	Name string `json:"Name"`
   /** 玩家头像 */
	Icon string `json:"Icon"`
   /** 初始英雄ID */
	RoleId int32 `json:"RoleId"`
   /** 挑战模式（1:1V1模式
2:4V4模式
） */
	Aimode int32 `json:"Aimode"`
   /** 奖杯数 */
	Cupnum int32 `json:"Cupnum"`
   /** 行为树AI */
	Ai int32 `json:"Ai"`
}
func (t *Cfg_AiPlayer_AiPlayer_Item) Init(Id int32,Name string,Icon string,RoleId int32,Aimode int32,Cupnum int32,Ai int32) {
	  t.Id = Id
	  t.Name = Name
	  t.Icon = Icon
	  t.RoleId = RoleId
	  t.Aimode = Aimode
	  t.Cupnum = Cupnum
	  t.Ai = Ai
	}
func (t *Cfg_AiPlayer_AiPlayer_Item) Clone() *Cfg_AiPlayer_AiPlayer_Item {
	return &Cfg_AiPlayer_AiPlayer_Item{
		Id:t.Id,
		Name:t.Name,
		Icon:t.Icon,
		RoleId:t.RoleId,
		Aimode:t.Aimode,
		Cupnum:t.Cupnum,
		Ai:t.Ai,
	}
}


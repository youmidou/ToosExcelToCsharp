package cfg_go
/**
由 Cfg_AiPlayer.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_AiPlayer struct{
	Aiplayer map[string]*Cfg_AiPlayer_Aiplayer_Item
}
type Cfg_AiPlayer_Aiplayer_Item struct {
   /** 主键 */
	Id int32 `json:"Id"`
   /** 玩家姓名 */
	Name string `json:"Name"`
   /** 玩家头像 */
	Icon string `json:"Icon"`
   /** 初始英雄ID */
	Roleid int32 `json:"Roleid"`
   /** 挑战模式 */
	Aimode int32 `json:"Aimode"`
   /** 奖杯数 */
	Cupnum int32 `json:"Cupnum"`
   /** 行为树AI */
	Ai int32 `json:"Ai"`
}
func (t *Cfg_AiPlayer_Aiplayer_Item) Init(Id int32,Name string,Icon string,Roleid int32,Aimode int32,Cupnum int32,Ai int32) {
	  t.Id = Id
	  t.Name = Name
	  t.Icon = Icon
	  t.Roleid = Roleid
	  t.Aimode = Aimode
	  t.Cupnum = Cupnum
	  t.Ai = Ai
	}
func (t *Cfg_AiPlayer_Aiplayer_Item) Clone() *Cfg_AiPlayer_Aiplayer_Item {
	return &Cfg_AiPlayer_Aiplayer_Item{
		Id:t.Id,
		Name:t.Name,
		Icon:t.Icon,
		Roleid:t.Roleid,
		Aimode:t.Aimode,
		Cupnum:t.Cupnum,
		Ai:t.Ai,
	}
}


package ExcelConfig
/**
由 cfg_AiPlayer.xlsx excel文件生成 ...
author:yh 
*/
type cfg_AiPlayer struct{
Aiplayer map[string]*cfg_AiPlayer_Aiplayer_Item
}
type cfg_AiPlayer_Aiplayer_Item struct {
   /** 主键 */
	Id int32 
   /** 玩家姓名 */
	Name string 
   /** 玩家头像 */
	Icon string 
   /** 初始英雄ID */
	Roleid int32 
   /** 挑战模式 */
	Aimode int32 
   /** 奖杯数 */
	Cupnum int32 
   /** 行为树AI */
	Ai int32 
}
func (t *cfg_AiPlayer_Aiplayer_Item) Init(Id int32,Name string,Icon string,Roleid int32,Aimode int32,Cupnum int32,Ai int32) {
	  t.Id = Id
	  t.Name = Name
	  t.Icon = Icon
	  t.Roleid = Roleid
	  t.Aimode = Aimode
	  t.Cupnum = Cupnum
	  t.Ai = Ai
	}


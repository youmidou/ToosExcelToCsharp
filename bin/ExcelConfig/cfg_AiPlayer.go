package ExcelConfig
/**
由 cfg_AiPlayer.xlsx excel文件生成 ...
author:yh 
*/
type cfg_AiPlayer struct{
	aiplayer map[string]*cfg_AiPlayer_aiplayer_Item
}
type cfg_AiPlayer_aiplayer_Item struct {
   /** 主键 */
	id int32 
   /** 玩家姓名 */
	name string 
   /** 玩家头像 */
	icon string 
   /** 初始英雄ID */
	roleid int32 
}
func (t *cfg_AiPlayer_aiplayer_Item) Init(id int32,name string,icon string,roleid int32) {
	  t.id = id
	  t.name = name
	  t.icon = icon
	  t.roleid = roleid
	}


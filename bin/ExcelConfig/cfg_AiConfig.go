package ExcelConfig
/**
由 cfg_AiConfig.xlsx excel文件生成 ...
author:yh 
*/
type cfg_AiConfig struct{
	ai map[string]*cfg_AiConfig_ai_Item
}
type cfg_AiConfig_ai_Item struct {
   /** 主键 */
	id int32 
   /** AI模式 */
	aimode int32 
   /** 奖杯数 */
	cupnum int32 
   /** ai玩家ID */
	playerid string 
   /** AI */
	AI string 
}
func (t *cfg_AiConfig_ai_Item) Init(id int32,aimode int32,cupnum int32,playerid string,AI string) {
	  t.id = id
	  t.aimode = aimode
	  t.cupnum = cupnum
	  t.playerid = playerid
	  t.AI = AI
	}


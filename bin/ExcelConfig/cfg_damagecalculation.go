package ExcelConfig
/**
由 cfg_damagecalculation.xlsx excel文件生成 ...
author:yh 
*/
type cfg_damagecalculation struct{
	damage map[string]*cfg_damagecalculation_damage_Item
}
type cfg_damagecalculation_damage_Item struct {
   /** 主键id */
	id int32 
   /** 消除类型 */
	eliminationtype int32 
   /** 棋子颜色 */
	color int32 
   /** 结算类型 */
	Damagetype int32 
}
func (t *cfg_damagecalculation_damage_Item) Init(id int32,eliminationtype int32,color int32,Damagetype int32) {
	  t.id = id
	  t.eliminationtype = eliminationtype
	  t.color = color
	  t.Damagetype = Damagetype
	}


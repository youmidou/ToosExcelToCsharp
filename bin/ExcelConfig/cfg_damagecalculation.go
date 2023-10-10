package ExcelConfig
/**
由 cfg_damagecalculation.xlsx excel文件生成 ...
author:yh 
*/
type cfg_damagecalculation struct{
Damage map[string]*cfg_damagecalculation_Damage_Item
}
type cfg_damagecalculation_Damage_Item struct {
   /** 主键id */
	Id int32 
   /** 消除类型 */
	EliminaTionType int32 
   /** 棋子颜色 */
	Color int32 
   /** 结算类型 */
	DamageType int32 
}
func (t *cfg_damagecalculation_Damage_Item) Init(Id int32,EliminaTionType int32,Color int32,DamageType int32) {
	  t.Id = Id
	  t.EliminaTionType = EliminaTionType
	  t.Color = Color
	  t.DamageType = DamageType
	}


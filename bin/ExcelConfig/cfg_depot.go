package ExcelConfig
/**
由 cfg_depot.xlsx excel文件生成 ...
author:yh 
*/
type cfg_depot struct{
	depot map[string]*cfg_depot_depot_Item
}
type cfg_depot_depot_Item struct {
   /** 主键 */
	id int32 
   /** 消除库类型 */
	type int32 
   /** 消除类型 */
	dispeltype int32 
   /** 棋子坐标 */
	coordinate string 
   /** 合成优先级 */
	priority int32 
}
func (t *cfg_depot_depot_Item) Init(id int32,type int32,dispeltype int32,coordinate string,priority int32) {
	  t.id = id
	  t.type = type
	  t.dispeltype = dispeltype
	  t.coordinate = coordinate
	  t.priority = priority
	}


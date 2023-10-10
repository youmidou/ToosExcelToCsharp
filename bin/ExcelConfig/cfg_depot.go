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
	Id int32 
   /** 消除库类型 */
	Detype int32 
   /** 消除类型 */
	DispelType int32 
   /** 棋子坐标 */
	Coordinate string 
   /** 合成优先级 */
	Priority int32 
}
func (t *cfg_depot_depot_Item) Init(Id int32,Detype int32,DispelType int32,Coordinate string,Priority int32) {
	  t.Id = Id
	  t.Detype = Detype
	  t.DispelType = DispelType
	  t.Coordinate = Coordinate
	  t.Priority = Priority
	}


package cfg_go
/**
由 Cfg_Depot.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Depot struct{
	depot map[string]*Cfg_Depot_depot_Item
}
type Cfg_Depot_depot_Item struct {
   /** 主键 */
	Id int32 `json:"Id"`
   /** 消除库类型 */
	Detype int32 `json:"Detype"`
   /** 消除类型 */
	DispelType int32 `json:"DispelType"`
   /** 棋子坐标 */
	Coordinate string `json:"Coordinate"`
   /** 合成优先级 */
	Priority int32 `json:"Priority"`
}
func (t *Cfg_Depot_depot_Item) Init(Id int32,Detype int32,DispelType int32,Coordinate string,Priority int32) {
	  t.Id = Id
	  t.Detype = Detype
	  t.DispelType = DispelType
	  t.Coordinate = Coordinate
	  t.Priority = Priority
	}
func (t *Cfg_Depot_depot_Item) Clone() *Cfg_Depot_depot_Item {
	return &Cfg_Depot_depot_Item{
		Id:t.Id,
		Detype:t.Detype,
		DispelType:t.DispelType,
		Coordinate:t.Coordinate,
		Priority:t.Priority,
	}
}


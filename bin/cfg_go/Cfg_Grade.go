package cfg_go
/**
由 Cfg_Grade.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Grade struct{
	Grade map[int32]*Cfg_Grade_Grade_Item
}
type Cfg_Grade_Grade_Item struct {
   /** 唯一值 */
	Id int32 `json:"Id"`
   /** 等级 */
	Rank int32 `json:"Rank"`
   /** 积分 */
	Score int32 `json:"Score"`
   /** 池子类型(1祝福，2天赋) */
	PondType int32 `json:"PondType"`
   /** 战斗角色模型缩放 */
	RoleScale float64 `json:"RoleScale"`
}
func (t *Cfg_Grade_Grade_Item) Init(Id int32,Rank int32,Score int32,PondType int32,RoleScale float64) {
	  t.Id = Id
	  t.Rank = Rank
	  t.Score = Score
	  t.PondType = PondType
	  t.RoleScale = RoleScale
	}
func (t *Cfg_Grade_Grade_Item) Clone() *Cfg_Grade_Grade_Item {
	return &Cfg_Grade_Grade_Item{
		Id:t.Id,
		Rank:t.Rank,
		Score:t.Score,
		PondType:t.PondType,
		RoleScale:t.RoleScale,
	}
}


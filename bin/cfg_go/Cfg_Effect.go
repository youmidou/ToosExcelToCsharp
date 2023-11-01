package cfg_go
/**
由 Cfg_Effect.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Effect struct{
	Effect map[string]*Cfg_Effect_Effect_Item
}
type Cfg_Effect_Effect_Item struct {
   /** 主键 */
	Id int32 `json:"Id"`
   /** 特效资源 */
	Effectres string `json:"Effectres"`
   /** 特效名称 */
	Des string `json:"Des"`
   /** 特效持续时间 */
	Time int32 `json:"Time"`
   /** 特效挂点 */
	Node int32 `json:"Node"`
   /** 延迟播放时间 */
	Delay int32 `json:"Delay"`
   /** 缩放系数 */
	Scale float64 `json:"Scale"`
}
func (t *Cfg_Effect_Effect_Item) Init(Id int32,Effectres string,Des string,Time int32,Node int32,Delay int32,Scale float64) {
	  t.Id = Id
	  t.Effectres = Effectres
	  t.Des = Des
	  t.Time = Time
	  t.Node = Node
	  t.Delay = Delay
	  t.Scale = Scale
	}
func (t *Cfg_Effect_Effect_Item) Clone() *Cfg_Effect_Effect_Item {
	return &Cfg_Effect_Effect_Item{
		Id:t.Id,
		Effectres:t.Effectres,
		Des:t.Des,
		Time:t.Time,
		Node:t.Node,
		Delay:t.Delay,
		Scale:t.Scale,
	}
}


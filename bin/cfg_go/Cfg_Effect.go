package cfg_go
/**
由 Cfg_Effect.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Effect struct{
	Effect map[int32]*Cfg_Effect_Effect_Item
}
type Cfg_Effect_Effect_Item struct {
   /** 主键 */
	Id int32 `json:"Id"`
   /** 特效资源 */
	EffectRes string `json:"EffectRes"`
   /** 特效名称 */
	EffectName string `json:"EffectName"`
   /** 特效持续时间 */
	Time int32 `json:"Time"`
   /** 特效挂点（注释:0、默认挂点） */
	Node int32 `json:"Node"`
   /** 延迟播放时间 */
	Delay int32 `json:"Delay"`
   /** 缩放系数 */
	Scale float64 `json:"Scale"`
   /** 偏移点位 */
	OffsetY float64 `json:"OffsetY"`
}
func (t *Cfg_Effect_Effect_Item) Init(Id int32,EffectRes string,EffectName string,Time int32,Node int32,Delay int32,Scale float64,OffsetY float64) {
	  t.Id = Id
	  t.EffectRes = EffectRes
	  t.EffectName = EffectName
	  t.Time = Time
	  t.Node = Node
	  t.Delay = Delay
	  t.Scale = Scale
	  t.OffsetY = OffsetY
	}
func (t *Cfg_Effect_Effect_Item) Clone() *Cfg_Effect_Effect_Item {
	return &Cfg_Effect_Effect_Item{
		Id:t.Id,
		EffectRes:t.EffectRes,
		EffectName:t.EffectName,
		Time:t.Time,
		Node:t.Node,
		Delay:t.Delay,
		Scale:t.Scale,
		OffsetY:t.OffsetY,
	}
}


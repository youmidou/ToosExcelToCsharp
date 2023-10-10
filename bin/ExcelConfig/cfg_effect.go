package ExcelConfig
/**
由 cfg_effect.xlsx excel文件生成 ...
author:yh 
*/
type cfg_effect struct{
Effect map[string]*cfg_effect_Effect_Item
}
type cfg_effect_Effect_Item struct {
   /** 主键 */
	Id int32 
   /** 特效资源 */
	Effectres string 
   /** 特效名称 */
	Des string 
   /** 特效持续时间 */
	Time int32 
   /** 特效挂点 */
	Node int32 
   /** 延迟播放时间 */
	Delay int32 
   /** 缩放系数 */
	Scel float64 
}
func (t *cfg_effect_Effect_Item) Init(Id int32,Effectres string,Des string,Time int32,Node int32,Delay int32,Scel float64) {
	  t.Id = Id
	  t.Effectres = Effectres
	  t.Des = Des
	  t.Time = Time
	  t.Node = Node
	  t.Delay = Delay
	  t.Scel = Scel
	}


package ExcelConfig
/**
由 cfg_effect.xlsx excel文件生成 ...
author:yh 
*/
type cfg_effect struct{
	effect map[string]*cfg_effect_effect_Item
}
type cfg_effect_effect_Item struct {
   /** 主键 */
	id int32 
   /** 特效资源 */
	effectres string 
   /** 特效名称 */
	des string 
   /** 特效持续时间 */
	time int32 
   /** 特效挂点 */
	node int32 
   /** 延迟播放时间 */
	delay int32 
   /** 缩放系数 */
	scel float64 
}
func (t *cfg_effect_effect_Item) Init(id int32,effectres string,des string,time int32,node int32,delay int32,scel float64) {
	  t.id = id
	  t.effectres = effectres
	  t.des = des
	  t.time = time
	  t.node = node
	  t.delay = delay
	  t.scel = scel
	}


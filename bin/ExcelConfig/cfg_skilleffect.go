package ExcelConfig
/**
由 cfg_skilleffect.xlsx excel文件生成 ...
author:yh 
*/
type cfg_skilleffect struct{
	skilleffect map[string]*cfg_skilleffect_skilleffect_Item
}
type cfg_skilleffect_skilleffect_Item struct {
   /** 主键 */
	id int32 
   /** 效果目标 */
	target int32 
   /** 效果类型 */
	effecttype int32 
   /** 具体数值 */
	value int32 
   /** 受击特效 */
	defeffect int32 
   /** 受击挂点 */
	hitpoint int32 
   /** 受击音效 */
	hitsound string 
}
func (t *cfg_skilleffect_skilleffect_Item) Init(id int32,target int32,effecttype int32,value int32,defeffect int32,hitpoint int32,hitsound string) {
	  t.id = id
	  t.target = target
	  t.effecttype = effecttype
	  t.value = value
	  t.defeffect = defeffect
	  t.hitpoint = hitpoint
	  t.hitsound = hitsound
	}


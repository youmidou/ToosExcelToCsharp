package ExcelConfig
/**
由 cfg_resoure.xlsx excel文件生成 ...
author:yh 
*/
type cfg_resoure struct{
	resoure map[string]*cfg_resoure_resoure_Item
}
type cfg_resoure_resoure_Item struct {
   /** 唯一值 */
	id int32 
   /** 资源预制体 */
	prefab string 
   /** 缩放比列 */
	scale float64 
   /** 名称 */
	name string 
}
func (t *cfg_resoure_resoure_Item) Init(id int32,prefab string,scale float64,name string) {
	  t.id = id
	  t.prefab = prefab
	  t.scale = scale
	  t.name = name
	}


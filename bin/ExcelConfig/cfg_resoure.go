package ExcelConfig
/**
由 cfg_resoure.xlsx excel文件生成 ...
author:yh 
*/
type cfg_resoure struct{
Resoure map[string]*cfg_resoure_Resoure_Item
}
type cfg_resoure_Resoure_Item struct {
   /** 唯一值 */
	Id int32 
   /** 资源预制体 */
	Prefab string 
   /** 缩放比列 */
	Scale float64 
   /** 名称 */
	Name string 
}
func (t *cfg_resoure_Resoure_Item) Init(Id int32,Prefab string,Scale float64,Name string) {
	  t.Id = Id
	  t.Prefab = Prefab
	  t.Scale = Scale
	  t.Name = Name
	}


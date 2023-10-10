package cfg
/**
由 Cfg_resoure.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_resoure struct{
Resoure map[string]*Cfg_resoure_Resoure_Item
}
type Cfg_resoure_Resoure_Item struct {
   /** 唯一值 */
	Id int32 
   /** 资源预制体 */
	Prefab string 
   /** 缩放比列 */
	Scale float64 
   /** 名称 */
	Name string 
}
func (t *Cfg_resoure_Resoure_Item) Init(Id int32,Prefab string,Scale float64,Name string) {
	  t.Id = Id
	  t.Prefab = Prefab
	  t.Scale = Scale
	  t.Name = Name
	}


package cfg_go
/**
由 Cfg_Resoure.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Resoure struct{
	Resoure map[string]*Cfg_Resoure_Resoure_Item
}
type Cfg_Resoure_Resoure_Item struct {
   /** 唯一值 */
	Id int32 `json:"Id"`
   /** 资源预制体 */
	Prefab string `json:"Prefab"`
   /** 缩放比列 */
	Scale float64 `json:"Scale"`
   /** 名称 */
	Name string `json:"Name"`
}
func (t *Cfg_Resoure_Resoure_Item) Init(Id int32,Prefab string,Scale float64,Name string) {
	  t.Id = Id
	  t.Prefab = Prefab
	  t.Scale = Scale
	  t.Name = Name
	}
func (t *Cfg_Resoure_Resoure_Item) Clone() *Cfg_Resoure_Resoure_Item {
	return &Cfg_Resoure_Resoure_Item{
		Id:t.Id,
		Prefab:t.Prefab,
		Scale:t.Scale,
		Name:t.Name,
	}
}


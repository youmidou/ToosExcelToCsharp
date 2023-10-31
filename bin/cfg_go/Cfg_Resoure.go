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
   /** 模型缩放比列 */
	Scale float64 `json:"Scale"`
   /** 模型名称 */
	Name string `json:"Name"`
   /** 升级特效 */
	Levelupeffect int32 `json:"Levelupeffect"`
   /** 死亡特效 */
	Dieeffect int32 `json:"Dieeffect"`
   /** 血条长宽高 */
	Bloodline string `json:"Bloodline"`
}
func (t *Cfg_Resoure_Resoure_Item) Init(Id int32,Prefab string,Scale float64,Name string,Levelupeffect int32,Dieeffect int32,Bloodline string) {
	  t.Id = Id
	  t.Prefab = Prefab
	  t.Scale = Scale
	  t.Name = Name
	  t.Levelupeffect = Levelupeffect
	  t.Dieeffect = Dieeffect
	  t.Bloodline = Bloodline
	}
func (t *Cfg_Resoure_Resoure_Item) Clone() *Cfg_Resoure_Resoure_Item {
	return &Cfg_Resoure_Resoure_Item{
		Id:t.Id,
		Prefab:t.Prefab,
		Scale:t.Scale,
		Name:t.Name,
		Levelupeffect:t.Levelupeffect,
		Dieeffect:t.Dieeffect,
		Bloodline:t.Bloodline,
	}
}


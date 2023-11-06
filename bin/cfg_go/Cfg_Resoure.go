package cfg_go
/**
由 Cfg_Resoure.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Resoure struct{
	Resoure map[int32]*Cfg_Resoure_Resoure_Item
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
	LevelUpEffect int32 `json:"LevelUpEffect"`
   /** 死亡特效 */
	DieEffect int32 `json:"DieEffect"`
   /** 血条长宽高 */
	Bloodline string `json:"Bloodline"`
}
func (t *Cfg_Resoure_Resoure_Item) Init(Id int32,Prefab string,Scale float64,Name string,LevelUpEffect int32,DieEffect int32,Bloodline string) {
	  t.Id = Id
	  t.Prefab = Prefab
	  t.Scale = Scale
	  t.Name = Name
	  t.LevelUpEffect = LevelUpEffect
	  t.DieEffect = DieEffect
	  t.Bloodline = Bloodline
	}
func (t *Cfg_Resoure_Resoure_Item) Clone() *Cfg_Resoure_Resoure_Item {
	return &Cfg_Resoure_Resoure_Item{
		Id:t.Id,
		Prefab:t.Prefab,
		Scale:t.Scale,
		Name:t.Name,
		LevelUpEffect:t.LevelUpEffect,
		DieEffect:t.DieEffect,
		Bloodline:t.Bloodline,
	}
}


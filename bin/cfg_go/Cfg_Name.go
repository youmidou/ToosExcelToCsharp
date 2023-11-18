package cfg_go
/**
由 Cfg_Name.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Name struct{
	Name map[int32]*Cfg_Name_Name_Item
}
type Cfg_Name_Name_Item struct {
   /** 主键 */
	Id int32 `json:"Id"`
   /** 名字 */
	Name string `json:"Name"`
   /** 头像 */
	Icon string `json:"Icon"`
   /** 头像框 */
	HeadIcon string `json:"HeadIcon"`
}
func (t *Cfg_Name_Name_Item) Init(Id int32,Name string,Icon string,HeadIcon string) {
	  t.Id = Id
	  t.Name = Name
	  t.Icon = Icon
	  t.HeadIcon = HeadIcon
	}
func (t *Cfg_Name_Name_Item) Clone() *Cfg_Name_Name_Item {
	return &Cfg_Name_Name_Item{
		Id:t.Id,
		Name:t.Name,
		Icon:t.Icon,
		HeadIcon:t.HeadIcon,
	}
}


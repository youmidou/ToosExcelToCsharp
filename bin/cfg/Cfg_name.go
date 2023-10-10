package cfg
/**
由 Cfg_name.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_name struct{
	Name map[string]*Cfg_name_Name_Item
}
type Cfg_name_Name_Item struct {
   /** 主键 */
	Id int32 `json:"Id"`
   /** 名字 */
	Name string `json:"Name"`
   /** 头像 */
	Icon string `json:"Icon"`
}
func (t *Cfg_name_Name_Item) Init(Id int32,Name string,Icon string) {
	  t.Id = Id
	  t.Name = Name
	  t.Icon = Icon
	}
func (t *Cfg_name_Name_Item) Clone() *Cfg_name_Name_Item {
	return &Cfg_name_Name_Item{
		Id:t.Id,
		Name:t.Name,
		Icon:t.Icon,
	}
}


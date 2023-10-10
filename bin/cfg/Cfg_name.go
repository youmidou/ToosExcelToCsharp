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
	Id int32 
   /** 名字 */
	Name string 
   /** 头像 */
	Icon string 
}
func (t *Cfg_name_Name_Item) Init(Id int32,Name string,Icon string) {
	  t.Id = Id
	  t.Name = Name
	  t.Icon = Icon
	}


package ExcelConfig
/**
由 cfg_name.xlsx excel文件生成 ...
author:yh 
*/
type cfg_name struct{
Name map[string]*cfg_name_Name_Item
}
type cfg_name_Name_Item struct {
   /** 主键 */
	Id int32 
   /** 名字 */
	Name string 
   /** 头像 */
	Icon string 
}
func (t *cfg_name_Name_Item) Init(Id int32,Name string,Icon string) {
	  t.Id = Id
	  t.Name = Name
	  t.Icon = Icon
	}


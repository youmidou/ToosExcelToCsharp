package ExcelConfig
/**
由 cfg_name.xlsx excel文件生成 ...
author:yh 
*/
type cfg_name struct{
	name map[string]*cfg_name_name_Item
}
type cfg_name_name_Item struct {
   /** 主键 */
	id int32 
   /** 名字 */
	name string 
   /** 头像 */
	icon string 
}
func (t *cfg_name_name_Item) Init(id int32,name string,icon string) {
	  t.id = id
	  t.name = name
	  t.icon = icon
	}


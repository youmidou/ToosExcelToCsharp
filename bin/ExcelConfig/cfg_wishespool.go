package ExcelConfig
/**
由 cfg_wishespool.xlsx excel文件生成 ...
author:yh 
*/
type cfg_wishespool struct{
	wishespool map[string]*cfg_wishespool_wishespool_Item
}
type cfg_wishespool_wishespool_Item struct {
   /** 主键id */
	id int32 
   /** 英雄等级 */
	level int32 
   /** 祝福类型 */
	wishestype int32 
   /** 祝福池 */
	wishespool string[] 
}
func (t *cfg_wishespool_wishespool_Item) Init(id int32,level int32,wishestype int32,wishespool string[]) {
	  t.id = id
	  t.level = level
	  t.wishestype = wishestype
	  t.wishespool = wishespool
	}


package ExcelConfig
/**
由 cfg_wishespool.xlsx excel文件生成 ...
author:yh 
*/
type cfg_wishespool struct{
Wishespool map[string]*cfg_wishespool_Wishespool_Item
}
type cfg_wishespool_Wishespool_Item struct {
   /** 主键id */
	Id int32 
   /** 英雄等级 */
	Level int32 
   /** 祝福类型 */
	WishesType int32 
   /** 祝福池 */
	WishesPool string 
}
func (t *cfg_wishespool_Wishespool_Item) Init(Id int32,Level int32,WishesType int32,WishesPool string) {
	  t.Id = Id
	  t.Level = Level
	  t.WishesType = WishesType
	  t.WishesPool = WishesPool
	}


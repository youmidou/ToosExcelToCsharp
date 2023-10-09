package ExcelConfig
/**
由 cfg_store.xlsx excel文件生成 ...
author:yh 
*/
type cfg_store struct{
	ProductList map[string]*cfg_store_ProductList_Item
}
type cfg_store_ProductList_Item struct {
   /** ID:1~999999 */
	id string 
   /** 内购购买key */
	key string 
   /** 购买金额(美刀) */
	pricel float64 
   /** 图标名 */
	test string[] 
}
func (t *cfg_store_ProductList_Item) Init(id string,key string,pricel float64,test string[]) {
	  t.id = id
	  t.key = key
	  t.pricel = pricel
	  t.test = test
	}


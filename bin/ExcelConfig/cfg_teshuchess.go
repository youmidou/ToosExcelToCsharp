package ExcelConfig
/**
由 cfg_teshuchess.xlsx excel文件生成 ...
author:yh 
*/
type cfg_teshuchess struct{
	teshuchess map[string]*cfg_teshuchess_teshuchess_Item
}
type cfg_teshuchess_teshuchess_Item struct {
   /** 主键 */
	id int32 
   /** 规则id */
	ruleid int32 
   /** 类型id */
	ruletype int32 
   /** 是否可移动 */
	ismove int32 
   /** 是否可选中 */
	choose int32 
   /** 是否可消除 */
	remove int32 
   /** 第1次相邻消除 */
	remove1 int32 
   /** 第2次相邻消除 */
	remove2 int32 
   /** 大于2次相邻消除 */
	remove3 int32 
   /** 存在时间 */
	time int32 
   /** 重复生成 */
	repeatable int32 
}
func (t *cfg_teshuchess_teshuchess_Item) Init(id int32,ruleid int32,ruletype int32,ismove int32,choose int32,remove int32,remove1 int32,remove2 int32,remove3 int32,time int32,repeatable int32) {
	  t.id = id
	  t.ruleid = ruleid
	  t.ruletype = ruletype
	  t.ismove = ismove
	  t.choose = choose
	  t.remove = remove
	  t.remove1 = remove1
	  t.remove2 = remove2
	  t.remove3 = remove3
	  t.time = time
	  t.repeatable = repeatable
	}


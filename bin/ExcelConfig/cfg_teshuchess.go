package ExcelConfig
/**
由 cfg_teshuchess.xlsx excel文件生成 ...
author:yh 
*/
type cfg_teshuchess struct{
Teshuchess map[string]*cfg_teshuchess_Teshuchess_Item
}
type cfg_teshuchess_Teshuchess_Item struct {
   /** 主键 */
	Id int32 
   /** 规则id */
	Ruleid int32 
   /** 类型id */
	Ruletype int32 
   /** 是否可移动 */
	Ismove int32 
   /** 是否可选中 */
	Choose int32 
   /** 是否可消除 */
	Remove int32 
   /** 第1次相邻消除 */
	Remove1 int32 
   /** 第2次相邻消除 */
	Remove2 int32 
   /** 大于2次相邻消除 */
	Remove3 int32 
   /** 存在时间 */
	Time int32 
   /** 重复生成 */
	Repeatable int32 
}
func (t *cfg_teshuchess_Teshuchess_Item) Init(Id int32,Ruleid int32,Ruletype int32,Ismove int32,Choose int32,Remove int32,Remove1 int32,Remove2 int32,Remove3 int32,Time int32,Repeatable int32) {
	  t.Id = Id
	  t.Ruleid = Ruleid
	  t.Ruletype = Ruletype
	  t.Ismove = Ismove
	  t.Choose = Choose
	  t.Remove = Remove
	  t.Remove1 = Remove1
	  t.Remove2 = Remove2
	  t.Remove3 = Remove3
	  t.Time = Time
	  t.Repeatable = Repeatable
	}


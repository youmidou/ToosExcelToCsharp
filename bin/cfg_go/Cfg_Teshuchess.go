package cfg_go
/**
由 Cfg_Teshuchess.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Teshuchess struct{
	Teshuchess map[string]*Cfg_Teshuchess_Teshuchess_Item
}
type Cfg_Teshuchess_Teshuchess_Item struct {
   /** 主键 */
	Id int32 `json:"Id"`
   /** 规则id */
	Ruleid int32 `json:"Ruleid"`
   /** 类型id */
	Ruletype int32 `json:"Ruletype"`
   /** 是否可移动 */
	Ismove int32 `json:"Ismove"`
   /** 是否可选中 */
	Choose int32 `json:"Choose"`
   /** 是否可消除 */
	Remove int32 `json:"Remove"`
   /** 第1次相邻消除 */
	Remove1 int32 `json:"Remove1"`
   /** 第2次相邻消除 */
	Remove2 int32 `json:"Remove2"`
   /** 大于2次相邻消除 */
	Remove3 int32 `json:"Remove3"`
   /** 存在时间 */
	Time int32 `json:"Time"`
   /** 重复生成 */
	Repeatable int32 `json:"Repeatable"`
}
func (t *Cfg_Teshuchess_Teshuchess_Item) Init(Id int32,Ruleid int32,Ruletype int32,Ismove int32,Choose int32,Remove int32,Remove1 int32,Remove2 int32,Remove3 int32,Time int32,Repeatable int32) {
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
func (t *Cfg_Teshuchess_Teshuchess_Item) Clone() *Cfg_Teshuchess_Teshuchess_Item {
	return &Cfg_Teshuchess_Teshuchess_Item{
		Id:t.Id,
		Ruleid:t.Ruleid,
		Ruletype:t.Ruletype,
		Ismove:t.Ismove,
		Choose:t.Choose,
		Remove:t.Remove,
		Remove1:t.Remove1,
		Remove2:t.Remove2,
		Remove3:t.Remove3,
		Time:t.Time,
		Repeatable:t.Repeatable,
	}
}


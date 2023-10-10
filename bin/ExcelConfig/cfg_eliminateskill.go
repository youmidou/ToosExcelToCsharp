package ExcelConfig
/**
由 cfg_eliminateskill.xlsx excel文件生成 ...
author:yh 
*/
type cfg_eliminateskill struct{
Eliminateskill map[string]*cfg_eliminateskill_Eliminateskill_Item
}
type cfg_eliminateskill_Eliminateskill_Item struct {
   /** 主键 */
	Id int32 
   /** 文本id */
	Nameid int32 
   /** 描述id */
	Descriptionid int32 
   /** 技能类型 */
	Skilltype int32 
   /** 使用条件 */
	Deplete string 
   /** 消除效果id */
	Eliminateid int32 
   /** 图标 */
	Skillicon string 
   /** 底框 */
	Bottomframe string 
   /** 可用时特效 */
	Effectskillok int32 
   /** 技能id */
	Heroskill int32 
   /** 英雄使用技能延迟时间 */
	Delaytime int32 
}
func (t *cfg_eliminateskill_Eliminateskill_Item) Init(Id int32,Nameid int32,Descriptionid int32,Skilltype int32,Deplete string,Eliminateid int32,Skillicon string,Bottomframe string,Effectskillok int32,Heroskill int32,Delaytime int32) {
	  t.Id = Id
	  t.Nameid = Nameid
	  t.Descriptionid = Descriptionid
	  t.Skilltype = Skilltype
	  t.Deplete = Deplete
	  t.Eliminateid = Eliminateid
	  t.Skillicon = Skillicon
	  t.Bottomframe = Bottomframe
	  t.Effectskillok = Effectskillok
	  t.Heroskill = Heroskill
	  t.Delaytime = Delaytime
	}


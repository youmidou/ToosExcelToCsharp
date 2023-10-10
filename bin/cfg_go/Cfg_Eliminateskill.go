package cfg_go
/**
由 Cfg_Eliminateskill.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Eliminateskill struct{
	Eliminateskill map[string]*Cfg_Eliminateskill_Eliminateskill_Item
}
type Cfg_Eliminateskill_Eliminateskill_Item struct {
   /** 主键 */
	Id int32 `json:"Id"`
   /** 文本id */
	Nameid int32 `json:"Nameid"`
   /** 描述id */
	Descriptionid int32 `json:"Descriptionid"`
   /** 技能类型 */
	Skilltype int32 `json:"Skilltype"`
   /** 使用条件 */
	Deplete string `json:"Deplete"`
   /** 消除效果id */
	Eliminateid int32 `json:"Eliminateid"`
   /** 图标 */
	Skillicon string `json:"Skillicon"`
   /** 底框 */
	Bottomframe string `json:"Bottomframe"`
   /** 可用时特效 */
	Effectskillok int32 `json:"Effectskillok"`
   /** 技能id */
	Heroskill int32 `json:"Heroskill"`
   /** 英雄使用技能延迟时间 */
	Delaytime int32 `json:"Delaytime"`
}
func (t *Cfg_Eliminateskill_Eliminateskill_Item) Init(Id int32,Nameid int32,Descriptionid int32,Skilltype int32,Deplete string,Eliminateid int32,Skillicon string,Bottomframe string,Effectskillok int32,Heroskill int32,Delaytime int32) {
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
func (t *Cfg_Eliminateskill_Eliminateskill_Item) Clone() *Cfg_Eliminateskill_Eliminateskill_Item {
	return &Cfg_Eliminateskill_Eliminateskill_Item{
		Id:t.Id,
		Nameid:t.Nameid,
		Descriptionid:t.Descriptionid,
		Skilltype:t.Skilltype,
		Deplete:t.Deplete,
		Eliminateid:t.Eliminateid,
		Skillicon:t.Skillicon,
		Bottomframe:t.Bottomframe,
		Effectskillok:t.Effectskillok,
		Heroskill:t.Heroskill,
		Delaytime:t.Delaytime,
	}
}


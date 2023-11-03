package cfg_go
/**
由 Cfg_Eliminateskill.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Eliminateskill struct{
	Eliminateeffect map[string]*Cfg_Eliminateskill_Eliminateeffect_Item
	Coordinate map[string]*Cfg_Eliminateskill_Coordinate_Item
	Eliminateskill map[string]*Cfg_Eliminateskill_Eliminateskill_Item
}
type Cfg_Eliminateskill_Eliminateskill_Item struct {
   /** 主键 */
	Id int32 `json:"Id"`
   /** 名称 */
	Nameid string `json:"Nameid"`
   /** 描述信息 */
	Descriptionid string `json:"Descriptionid"`
   /** 消除类型 */
	ClearType int32 `json:"ClearType"`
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
func (t *Cfg_Eliminateskill_Eliminateskill_Item) Init(Id int32,Nameid string,Descriptionid string,ClearType int32,Skilltype int32,Deplete string,Eliminateid int32,Skillicon string,Bottomframe string,Effectskillok int32,Heroskill int32,Delaytime int32) {
	  t.Id = Id
	  t.Nameid = Nameid
	  t.Descriptionid = Descriptionid
	  t.ClearType = ClearType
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
		ClearType:t.ClearType,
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

type Cfg_Eliminateskill_Eliminateeffect_Item struct {
   /** 效果ID */
	Id int32 `json:"Id"`
   /** 棋子颜色 */
	Colorid int32 `json:"Colorid"`
   /** 消除类型
 */
	Dispeltype int32 `json:"Dispeltype"`
   /** 棋子自身消除 */
	Combinationeffect1 string `json:"Combinationeffect1"`
   /** 棋子爆炸消除 */
	Combinationeffect2 string `json:"Combinationeffect2"`
   /** 第三阶段 */
	Combinationeffect3 string `json:"Combinationeffect3"`
   /** 特殊消除播放时间 */
	Effectplaytime int32 `json:"Effectplaytime"`
   /** 飞行时间 */
	EffectFlytime int32 `json:"EffectFlytime"`
   /** 消除播放时间 */
	Playtime int32 `json:"Playtime"`
   /** 特效总时间 */
	Endplaytime int32 `json:"Endplaytime"`
   /** 爆炸影响 */
	Chessstage int32 `json:"Chessstage"`
   /** 一字消执行时间 */
	YzixiaoTime string `json:"YzixiaoTime"`
}
func (t *Cfg_Eliminateskill_Eliminateeffect_Item) Init(Id int32,Colorid int32,Dispeltype int32,Combinationeffect1 string,Combinationeffect2 string,Combinationeffect3 string,Effectplaytime int32,EffectFlytime int32,Playtime int32,Endplaytime int32,Chessstage int32,YzixiaoTime string) {
	  t.Id = Id
	  t.Colorid = Colorid
	  t.Dispeltype = Dispeltype
	  t.Combinationeffect1 = Combinationeffect1
	  t.Combinationeffect2 = Combinationeffect2
	  t.Combinationeffect3 = Combinationeffect3
	  t.Effectplaytime = Effectplaytime
	  t.EffectFlytime = EffectFlytime
	  t.Playtime = Playtime
	  t.Endplaytime = Endplaytime
	  t.Chessstage = Chessstage
	  t.YzixiaoTime = YzixiaoTime
	}
func (t *Cfg_Eliminateskill_Eliminateeffect_Item) Clone() *Cfg_Eliminateskill_Eliminateeffect_Item {
	return &Cfg_Eliminateskill_Eliminateeffect_Item{
		Id:t.Id,
		Colorid:t.Colorid,
		Dispeltype:t.Dispeltype,
		Combinationeffect1:t.Combinationeffect1,
		Combinationeffect2:t.Combinationeffect2,
		Combinationeffect3:t.Combinationeffect3,
		Effectplaytime:t.Effectplaytime,
		EffectFlytime:t.EffectFlytime,
		Playtime:t.Playtime,
		Endplaytime:t.Endplaytime,
		Chessstage:t.Chessstage,
		YzixiaoTime:t.YzixiaoTime,
	}
}

type Cfg_Eliminateskill_Coordinate_Item struct {
   /** 主键ID */
	id int32 `json:"id"`
   /** 参数：
 */
	a_arrayints_init_value string `json:"a_arrayints_init_value"`
}
func (t *Cfg_Eliminateskill_Coordinate_Item) Init(id int32,a_arrayints_init_value string) {
	  t.id = id
	  t.a_arrayints_init_value = a_arrayints_init_value
	}
func (t *Cfg_Eliminateskill_Coordinate_Item) Clone() *Cfg_Eliminateskill_Coordinate_Item {
	return &Cfg_Eliminateskill_Coordinate_Item{
		id:t.id,
		a_arrayints_init_value:t.a_arrayints_init_value,
	}
}


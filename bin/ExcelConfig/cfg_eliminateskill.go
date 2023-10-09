package ExcelConfig
/**
由 cfg_eliminateskill.xlsx excel文件生成 ...
author:yh 
*/
type cfg_eliminateskill struct{
	eliminateskill map[string]*cfg_eliminateskill_eliminateskill_Item
}
type cfg_eliminateskill_eliminateskill_Item struct {
   /** 主键 */
	id int32 
   /** 文本id */
	nameid int32 
   /** 描述id */
	descriptionid int32 
   /** 技能类型 */
	skilltype int32 
   /** 使用条件 */
	deplete string 
   /** 消除效果id */
	eliminateid int32 
   /** 图标 */
	skillicon string 
   /** 底框 */
	bottomframe string 
   /** 可用时特效 */
	effectskillok int32 
   /** 技能id */
	heroskill int32 
   /** 英雄使用技能延迟时间 */
	delaytime int32 
}
func (t *cfg_eliminateskill_eliminateskill_Item) Init(id int32,nameid int32,descriptionid int32,skilltype int32,deplete string,eliminateid int32,skillicon string,bottomframe string,effectskillok int32,heroskill int32,delaytime int32) {
	  t.id = id
	  t.nameid = nameid
	  t.descriptionid = descriptionid
	  t.skilltype = skilltype
	  t.deplete = deplete
	  t.eliminateid = eliminateid
	  t.skillicon = skillicon
	  t.bottomframe = bottomframe
	  t.effectskillok = effectskillok
	  t.heroskill = heroskill
	  t.delaytime = delaytime
	}


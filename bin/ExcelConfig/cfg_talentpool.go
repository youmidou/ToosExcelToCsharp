package ExcelConfig
/**
由 cfg_talentpool.xlsx excel文件生成 ...
author:yh 
*/
type cfg_talentpool struct{
	talentpool map[string]*cfg_talentpool_talentpool_Item
}
type cfg_talentpool_talentpool_Item struct {
   /** 主键id */
	id int32 
   /** 英雄等级 */
	level int32 
   /** 天赋类型 */
	talenttype int32 
   /** 天赋池 */
	talentpool string[] 
}
func (t *cfg_talentpool_talentpool_Item) Init(id int32,level int32,talenttype int32,talentpool string[]) {
	  t.id = id
	  t.level = level
	  t.talenttype = talenttype
	  t.talentpool = talentpool
	}


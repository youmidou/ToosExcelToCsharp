package ExcelConfig
/**
由 cfg_grade.xlsx excel文件生成 ...
author:yh 
*/
type cfg_grade struct{
grade map[string]*cfg_grade_grade_Item
RoleInfo map[string]*cfg_grade_RoleInfo_Item
}
type cfg_grade_grade_Item struct {
   /**  */
	id string 
   /**  */
	rank string 
   /**  */
	score string 
   /**  */
	Type string 
   /**  */
	rolescale string 
}
func (t *cfg_grade_grade_Item) Init(id string,rank string,score string,Type string,rolescale string) {
	  t.id = id
	  t.rank = rank
	  t.score = score
	  t.Type = Type
	  t.rolescale = rolescale
	}

type cfg_grade_RoleInfo_Item struct {
   /**  */
	id string 
   /**  */
	name string 
   /**  */
	model string 
   /**  */
	icon string 
   /**  */
	hp string 
   /**  */
	roundSpeed string 
   /**  */
	walkSpeed string 
   /**  */
	runSpeed string 
}
func (t *cfg_grade_RoleInfo_Item) Init(id string,name string,model string,icon string,hp string,roundSpeed string,walkSpeed string,runSpeed string) {
	  t.id = id
	  t.name = name
	  t.model = model
	  t.icon = icon
	  t.hp = hp
	  t.roundSpeed = roundSpeed
	  t.walkSpeed = walkSpeed
	  t.runSpeed = runSpeed
	}


package ExcelConfig
/**
由 cfg_quanju.xlsx excel文件生成 ...
author:yh 
*/
type cfg_quanju struct{
	quanju map[string]*cfg_quanju_quanju_Item
}
type cfg_quanju_quanju_Item struct {
   /** 唯一值 */
	id int32 
   /** 消除单个棋子积分值 */
	score int32 
   /** 伤害棋子造成伤害值 */
	damage int32 
   /** 生命棋子恢复生命值 */
	HP float64 
   /** 初始步数 */
	stepnumber int32 
   /** 步数恢复时间 */
	recover int32 
   /** 最大存储步数 */
	stepmax int32 
   /** 连击判断时间 */
	connecttime int32 
   /** 连击额外得分 */
	connectscore int32 
   /** 祝福类型 */
	type string 
   /** 普攻技能延迟使用时间 */
	skilltime int32 
}
func (t *cfg_quanju_quanju_Item) Init(id int32,score int32,damage int32,HP float64,stepnumber int32,recover int32,stepmax int32,connecttime int32,connectscore int32,type string,skilltime int32) {
	  t.id = id
	  t.score = score
	  t.damage = damage
	  t.HP = HP
	  t.stepnumber = stepnumber
	  t.recover = recover
	  t.stepmax = stepmax
	  t.connecttime = connecttime
	  t.connectscore = connectscore
	  t.type = type
	  t.skilltime = skilltime
	}


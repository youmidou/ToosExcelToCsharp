package ExcelConfig
/**
由 cfg_quanju.xlsx excel文件生成 ...
author:yh 
*/
type cfg_quanju struct{
Quanju map[string]*cfg_quanju_Quanju_Item
}
type cfg_quanju_Quanju_Item struct {
   /** 唯一值 */
	Id int32 
   /** 消除单个棋子积分值 */
	Score int32 
   /** 伤害棋子造成伤害值 */
	Damage int32 
   /** 生命棋子恢复生命值 */
	Hp float64 
   /** 初始步数 */
	Stepnumber int32 
   /** 步数恢复时间 */
	Recover int32 
   /** 最大存储步数 */
	Stepmax int32 
   /** 连击判断时间 */
	Connecttime int32 
   /** 连击额外得分 */
	Connectscore int32 
   /** 祝福类型 */
	BlessType string 
   /** 普攻技能延迟使用时间 */
	Skilltime int32 
}
func (t *cfg_quanju_Quanju_Item) Init(Id int32,Score int32,Damage int32,Hp float64,Stepnumber int32,Recover int32,Stepmax int32,Connecttime int32,Connectscore int32,BlessType string,Skilltime int32) {
	  t.Id = Id
	  t.Score = Score
	  t.Damage = Damage
	  t.Hp = Hp
	  t.Stepnumber = Stepnumber
	  t.Recover = Recover
	  t.Stepmax = Stepmax
	  t.Connecttime = Connecttime
	  t.Connectscore = Connectscore
	  t.BlessType = BlessType
	  t.Skilltime = Skilltime
	}


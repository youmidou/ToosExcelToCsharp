package cfg_go
/**
由 Cfg_Quanju.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Quanju struct{
	Quanju map[string]*Cfg_Quanju_Quanju_Item
}
type Cfg_Quanju_Quanju_Item struct {
   /** 唯一值 */
	Id int32 `json:"Id"`
   /** 消除单个棋子积分值 */
	Score int32 `json:"Score"`
   /** 伤害棋子造成伤害值系数 */
	Damage int32 `json:"Damage"`
   /** 生命棋子恢复生命值系数 */
	Hp float64 `json:"Hp"`
   /** 初始步数 */
	Stepnumber int32 `json:"Stepnumber"`
   /** 步数恢复时间 */
	Recover int32 `json:"Recover"`
   /** 最大存储步数 */
	Stepmax int32 `json:"Stepmax"`
   /** 连击判断时间 */
	Connecttime int32 `json:"Connecttime"`
   /** 连击额外得分 */
	Connectscore int32 `json:"Connectscore"`
   /** 筛选天赋数量 */
	Upnumber int32 `json:"Upnumber"`
   /** 祝福类型 */
	BlessType string `json:"BlessType"`
   /** 普攻技能延迟使用时间 */
	Skilltime int32 `json:"Skilltime"`
   /** 天赋悬浮外观 */
	Talentface string `json:"Talentface"`
   /** 悬浮外观缩放 */
	FaceScale string `json:"FaceScale"`
   /** 获取祝福天赋时特效 */
	AchieveEffect int32 `json:"AchieveEffect"`
}
func (t *Cfg_Quanju_Quanju_Item) Init(Id int32,Score int32,Damage int32,Hp float64,Stepnumber int32,Recover int32,Stepmax int32,Connecttime int32,Connectscore int32,Upnumber int32,BlessType string,Skilltime int32,Talentface string,FaceScale string,AchieveEffect int32) {
	  t.Id = Id
	  t.Score = Score
	  t.Damage = Damage
	  t.Hp = Hp
	  t.Stepnumber = Stepnumber
	  t.Recover = Recover
	  t.Stepmax = Stepmax
	  t.Connecttime = Connecttime
	  t.Connectscore = Connectscore
	  t.Upnumber = Upnumber
	  t.BlessType = BlessType
	  t.Skilltime = Skilltime
	  t.Talentface = Talentface
	  t.FaceScale = FaceScale
	  t.AchieveEffect = AchieveEffect
	}
func (t *Cfg_Quanju_Quanju_Item) Clone() *Cfg_Quanju_Quanju_Item {
	return &Cfg_Quanju_Quanju_Item{
		Id:t.Id,
		Score:t.Score,
		Damage:t.Damage,
		Hp:t.Hp,
		Stepnumber:t.Stepnumber,
		Recover:t.Recover,
		Stepmax:t.Stepmax,
		Connecttime:t.Connecttime,
		Connectscore:t.Connectscore,
		Upnumber:t.Upnumber,
		BlessType:t.BlessType,
		Skilltime:t.Skilltime,
		Talentface:t.Talentface,
		FaceScale:t.FaceScale,
		AchieveEffect:t.AchieveEffect,
	}
}


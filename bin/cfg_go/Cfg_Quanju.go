package cfg_go
/**
由 Cfg_Quanju.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Quanju struct{
	Quanju map[int32]*Cfg_Quanju_Quanju_Item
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
	StepMax int32 `json:"StepMax"`
   /** 连击判断时间 */
	ConnectTime int32 `json:"ConnectTime"`
   /** 连击额外得分 */
	ConnectScore int32 `json:"ConnectScore"`
   /** 筛选天赋数量 */
	UpNumber int32 `json:"UpNumber"`
   /** 祝福类型 */
	BlessType string `json:"BlessType"`
   /** 普攻技能延迟使用时间 */
	SkillTime int32 `json:"SkillTime"`
   /** 天赋悬浮外观(注释：天赋ID,模型id
) */
	TalentFace string `json:"TalentFace"`
   /** 悬浮外观缩放(注释：等级,缩放比列
） */
	FaceScale string `json:"FaceScale"`
   /** 获取祝福天赋时特效 */
	AchieveEffect int32 `json:"AchieveEffect"`
}
func (t *Cfg_Quanju_Quanju_Item) Init(Id int32,Score int32,Damage int32,Hp float64,Stepnumber int32,Recover int32,StepMax int32,ConnectTime int32,ConnectScore int32,UpNumber int32,BlessType string,SkillTime int32,TalentFace string,FaceScale string,AchieveEffect int32) {
	  t.Id = Id
	  t.Score = Score
	  t.Damage = Damage
	  t.Hp = Hp
	  t.Stepnumber = Stepnumber
	  t.Recover = Recover
	  t.StepMax = StepMax
	  t.ConnectTime = ConnectTime
	  t.ConnectScore = ConnectScore
	  t.UpNumber = UpNumber
	  t.BlessType = BlessType
	  t.SkillTime = SkillTime
	  t.TalentFace = TalentFace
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
		StepMax:t.StepMax,
		ConnectTime:t.ConnectTime,
		ConnectScore:t.ConnectScore,
		UpNumber:t.UpNumber,
		BlessType:t.BlessType,
		SkillTime:t.SkillTime,
		TalentFace:t.TalentFace,
		FaceScale:t.FaceScale,
		AchieveEffect:t.AchieveEffect,
	}
}


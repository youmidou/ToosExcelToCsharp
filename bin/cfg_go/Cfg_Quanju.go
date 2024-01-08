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
   /** 角色升级特效 */
	LevelUp int32 `json:"LevelUp"`
   /** 初始步数 */
	Stepnumber int32 `json:"Stepnumber"`
   /** 时间恢复方式 */
	RecoverTes int32 `json:"RecoverTes"`
   /** 步数恢复时间 */
	Recover int32 `json:"Recover"`
   /** 恢复步数次数 */
	ResStep int32 `json:"ResStep"`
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
   /** 挂件悬浮外观(注释：祝福ID,模型id
) */
	TalentFace string `json:"TalentFace"`
   /** 悬浮外观缩放(注释：等级,缩放比列
） */
	FaceScale string `json:"FaceScale"`
   /** 获取祝福天赋时特效 */
	AchieveEffect int32 `json:"AchieveEffect"`
   /** 技能激活特效 */
	ActEffect int32 `json:"ActEffect"`
   /** AI释放间隔时间（注释：AI移动棋子间隔时间） */
	FreeTime int32 `json:"FreeTime"`
   /** 挂件拖尾效果 */
	TrailEffect string `json:"TrailEffect"`
   /** 道具消耗步数 */
	Consume int32 `json:"Consume"`
   /** 血量闪屏 */
	Splash int32 `json:"Splash"`
   /** 技能池1 */
	SkillPool1 string `json:"SkillPool1"`
   /** 技能池2 */
	SkillPool2 string `json:"SkillPool2"`
   /** combo间隔时间 */
	TimeCombo int32 `json:"TimeCombo"`
   /** 动作优先级释放 */
	ActionPriority string `json:"ActionPriority"`
   /** 天赋刷新消耗 */
	UsePrice string `json:"UsePrice"`
   /** 天赋池子 */
	TalentPool string `json:"TalentPool"`
   /** 死亡模型 */
	DeadModel int32 `json:"DeadModel"`
   /** combo绝招数 */
	ComboNum int32 `json:"ComboNum"`
}
func (t *Cfg_Quanju_Quanju_Item) Init(Id int32,Score int32,Damage int32,Hp float64,LevelUp int32,Stepnumber int32,RecoverTes int32,Recover int32,ResStep int32,ConnectTime int32,ConnectScore int32,UpNumber int32,BlessType string,SkillTime int32,TalentFace string,FaceScale string,AchieveEffect int32,ActEffect int32,FreeTime int32,TrailEffect string,Consume int32,Splash int32,SkillPool1 string,SkillPool2 string,TimeCombo int32,ActionPriority string,UsePrice string,TalentPool string,DeadModel int32,ComboNum int32) {
	  t.Id = Id
	  t.Score = Score
	  t.Damage = Damage
	  t.Hp = Hp
	  t.LevelUp = LevelUp
	  t.Stepnumber = Stepnumber
	  t.RecoverTes = RecoverTes
	  t.Recover = Recover
	  t.ResStep = ResStep
	  t.ConnectTime = ConnectTime
	  t.ConnectScore = ConnectScore
	  t.UpNumber = UpNumber
	  t.BlessType = BlessType
	  t.SkillTime = SkillTime
	  t.TalentFace = TalentFace
	  t.FaceScale = FaceScale
	  t.AchieveEffect = AchieveEffect
	  t.ActEffect = ActEffect
	  t.FreeTime = FreeTime
	  t.TrailEffect = TrailEffect
	  t.Consume = Consume
	  t.Splash = Splash
	  t.SkillPool1 = SkillPool1
	  t.SkillPool2 = SkillPool2
	  t.TimeCombo = TimeCombo
	  t.ActionPriority = ActionPriority
	  t.UsePrice = UsePrice
	  t.TalentPool = TalentPool
	  t.DeadModel = DeadModel
	  t.ComboNum = ComboNum
	}
func (t *Cfg_Quanju_Quanju_Item) Clone() *Cfg_Quanju_Quanju_Item {
	return &Cfg_Quanju_Quanju_Item{
		Id:t.Id,
		Score:t.Score,
		Damage:t.Damage,
		Hp:t.Hp,
		LevelUp:t.LevelUp,
		Stepnumber:t.Stepnumber,
		RecoverTes:t.RecoverTes,
		Recover:t.Recover,
		ResStep:t.ResStep,
		ConnectTime:t.ConnectTime,
		ConnectScore:t.ConnectScore,
		UpNumber:t.UpNumber,
		BlessType:t.BlessType,
		SkillTime:t.SkillTime,
		TalentFace:t.TalentFace,
		FaceScale:t.FaceScale,
		AchieveEffect:t.AchieveEffect,
		ActEffect:t.ActEffect,
		FreeTime:t.FreeTime,
		TrailEffect:t.TrailEffect,
		Consume:t.Consume,
		Splash:t.Splash,
		SkillPool1:t.SkillPool1,
		SkillPool2:t.SkillPool2,
		TimeCombo:t.TimeCombo,
		ActionPriority:t.ActionPriority,
		UsePrice:t.UsePrice,
		TalentPool:t.TalentPool,
		DeadModel:t.DeadModel,
		ComboNum:t.ComboNum,
	}
}


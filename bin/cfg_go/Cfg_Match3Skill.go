package cfg_go
/**
由 Cfg_Match3Skill.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Match3Skill struct{
	Match3Skill map[int32]*Cfg_Match3Skill_Match3Skill_Item
	Match3ChessboardSkill map[int32]*Cfg_Match3Skill_Match3ChessboardSkill_Item
	ChessboardEffect map[int32]*Cfg_Match3Skill_ChessboardEffect_Item
}
type Cfg_Match3Skill_Match3ChessboardSkill_Item struct {
   /** 主键 */
	Id int32 `json:"Id"`
   /** 名称 */
	Name string `json:"Name"`
   /** 描述信息 */
	Description string `json:"Description"`
   /** 消除类型
(
1、大招
2、祝福
3、其他
) */
	ClearType int32 `json:"ClearType"`
   /** 是否需要选棋子
(1，需要
2、不需
) */
	Point int32 `json:"Point"`
   /** 激活棋子颜色
（1、绿色
2、蓝色
3、紫色
4、黄色
5、红色） */
	ActiveColor int32 `json:"ActiveColor"`
   /** 激活数量 */
	ActiveNum int32 `json:"ActiveNum"`
   /** 消除效果id(读取ChessboardSkillInfo的ID
) */
	BoardSkillIId int32 `json:"BoardSkillIId"`
   /** 图标 */
	SkillIcon string `json:"SkillIcon"`
   /** 底框 */
	BottomFrame string `json:"BottomFrame"`
   /** 可用时特效 */
	EffectsKillok int32 `json:"EffectsKillok"`
   /** 英雄使用技能延迟时间 */
	DelayTime int32 `json:"DelayTime"`
}
func (t *Cfg_Match3Skill_Match3ChessboardSkill_Item) Init(Id int32,Name string,Description string,ClearType int32,Point int32,ActiveColor int32,ActiveNum int32,BoardSkillIId int32,SkillIcon string,BottomFrame string,EffectsKillok int32,DelayTime int32) {
	  t.Id = Id
	  t.Name = Name
	  t.Description = Description
	  t.ClearType = ClearType
	  t.Point = Point
	  t.ActiveColor = ActiveColor
	  t.ActiveNum = ActiveNum
	  t.BoardSkillIId = BoardSkillIId
	  t.SkillIcon = SkillIcon
	  t.BottomFrame = BottomFrame
	  t.EffectsKillok = EffectsKillok
	  t.DelayTime = DelayTime
	}
func (t *Cfg_Match3Skill_Match3ChessboardSkill_Item) Clone() *Cfg_Match3Skill_Match3ChessboardSkill_Item {
	return &Cfg_Match3Skill_Match3ChessboardSkill_Item{
		Id:t.Id,
		Name:t.Name,
		Description:t.Description,
		ClearType:t.ClearType,
		Point:t.Point,
		ActiveColor:t.ActiveColor,
		ActiveNum:t.ActiveNum,
		BoardSkillIId:t.BoardSkillIId,
		SkillIcon:t.SkillIcon,
		BottomFrame:t.BottomFrame,
		EffectsKillok:t.EffectsKillok,
		DelayTime:t.DelayTime,
	}
}

type Cfg_Match3Skill_ChessboardEffect_Item struct {
   /** 棋盘消除id */
	Id int32 `json:"Id"`
   /** 消除类型 */
	DispelType int32 `json:"DispelType"`
   /** 是否选择棋子 */
	Chose int32 `json:"Chose"`
   /** 类型参数 */
	Parameter int32 `json:"Parameter"`
   /** 消除效果 */
	Effects string `json:"Effects"`
}
func (t *Cfg_Match3Skill_ChessboardEffect_Item) Init(Id int32,DispelType int32,Chose int32,Parameter int32,Effects string) {
	  t.Id = Id
	  t.DispelType = DispelType
	  t.Chose = Chose
	  t.Parameter = Parameter
	  t.Effects = Effects
	}
func (t *Cfg_Match3Skill_ChessboardEffect_Item) Clone() *Cfg_Match3Skill_ChessboardEffect_Item {
	return &Cfg_Match3Skill_ChessboardEffect_Item{
		Id:t.Id,
		DispelType:t.DispelType,
		Chose:t.Chose,
		Parameter:t.Parameter,
		Effects:t.Effects,
	}
}

type Cfg_Match3Skill_Match3Skill_Item struct {
   /** 主键 */
	Id int32 `json:"Id"`
   /** 英雄技能ID */
	HeroSkillIds string `json:"HeroSkillIds"`
   /** 英雄大招ID（棋盘） */
	ChessboardSkillIds string `json:"ChessboardSkillIds"`
   /** 描述 */
	Description string `json:"Description"`
}
func (t *Cfg_Match3Skill_Match3Skill_Item) Init(Id int32,HeroSkillIds string,ChessboardSkillIds string,Description string) {
	  t.Id = Id
	  t.HeroSkillIds = HeroSkillIds
	  t.ChessboardSkillIds = ChessboardSkillIds
	  t.Description = Description
	}
func (t *Cfg_Match3Skill_Match3Skill_Item) Clone() *Cfg_Match3Skill_Match3Skill_Item {
	return &Cfg_Match3Skill_Match3Skill_Item{
		Id:t.Id,
		HeroSkillIds:t.HeroSkillIds,
		ChessboardSkillIds:t.ChessboardSkillIds,
		Description:t.Description,
	}
}


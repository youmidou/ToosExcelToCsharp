package cfg_go
/**
由 Cfg_Qchess.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Qchess struct{
	Qchess map[int32]*Cfg_Qchess_Qchess_Item
}
type Cfg_Qchess_Qchess_Item struct {
   /** 棋子ID */
	Id int32 `json:"Id"`
   /** 棋子名称 */
	Name string `json:"Name"`
   /** 棋子类型
（1：普通棋子
2：小飞机
3：一字消（横向）
4：一字消（竖向）
5：小炸弹
6：同色消
7 冰冻棋子
8 不可破坏棋子
） */
	Type int32 `json:"Type"`
   /** 棋子颜色
(0、无颜色
1、绿色
2、蓝色
3、紫色
4、金色
5、红色
) */
	Color int32 `json:"Color"`
   /** 特殊规则 */
	SpecialPawn int32 `json:"SpecialPawn"`
   /** 双色棋子 */
	ColorChess string `json:"ColorChess"`
   /** 棋子预制体 */
	Prefab string `json:"Prefab"`
   /** 棋子模型碰撞体积
格式：x,y,z
万分比 */
	CheeseScale string `json:"CheeseScale"`
   /** 棋子移动时间 */
	MoveSpeed int32 `json:"MoveSpeed"`
   /** 棋子掉落时间 */
	DropSpeed int32 `json:"DropSpeed"`
   /** 棋子碰撞消失时间 */
	EliminateTime int32 `json:"EliminateTime"`
   /** 特殊棋子存在时间 */
	TimeLast int32 `json:"TimeLast"`
   /** 棋子消除爆炸特效 */
	Trigger int32 `json:"Trigger"`
   /** 棋子使用优先级
（AI） */
	Usepriority int32 `json:"Usepriority"`
   /** 棋子合成优先级
（AI） */
	Bornpriority int32 `json:"Bornpriority"`
   /** 特殊棋子合成特效 */
	CompositeEffect int32 `json:"CompositeEffect"`
   /** 棋子提示特效（棋子本身） */
	PromptEffect int32 `json:"PromptEffect"`
   /** 棋子选中特效（棋子位置） */
	ChoseEffect int32 `json:"ChoseEffect"`
   /** 棋子拖尾特效 */
	TrailEffect int32 `json:"TrailEffect"`
   /** 激活特效（棋子本身） */
	ActiveEffect int32 `json:"ActiveEffect"`
}
func (t *Cfg_Qchess_Qchess_Item) Init(Id int32,Name string,Type int32,Color int32,SpecialPawn int32,ColorChess string,Prefab string,CheeseScale string,MoveSpeed int32,DropSpeed int32,EliminateTime int32,TimeLast int32,Trigger int32,Usepriority int32,Bornpriority int32,CompositeEffect int32,PromptEffect int32,ChoseEffect int32,TrailEffect int32,ActiveEffect int32) {
	  t.Id = Id
	  t.Name = Name
	  t.Type = Type
	  t.Color = Color
	  t.SpecialPawn = SpecialPawn
	  t.ColorChess = ColorChess
	  t.Prefab = Prefab
	  t.CheeseScale = CheeseScale
	  t.MoveSpeed = MoveSpeed
	  t.DropSpeed = DropSpeed
	  t.EliminateTime = EliminateTime
	  t.TimeLast = TimeLast
	  t.Trigger = Trigger
	  t.Usepriority = Usepriority
	  t.Bornpriority = Bornpriority
	  t.CompositeEffect = CompositeEffect
	  t.PromptEffect = PromptEffect
	  t.ChoseEffect = ChoseEffect
	  t.TrailEffect = TrailEffect
	  t.ActiveEffect = ActiveEffect
	}
func (t *Cfg_Qchess_Qchess_Item) Clone() *Cfg_Qchess_Qchess_Item {
	return &Cfg_Qchess_Qchess_Item{
		Id:t.Id,
		Name:t.Name,
		Type:t.Type,
		Color:t.Color,
		SpecialPawn:t.SpecialPawn,
		ColorChess:t.ColorChess,
		Prefab:t.Prefab,
		CheeseScale:t.CheeseScale,
		MoveSpeed:t.MoveSpeed,
		DropSpeed:t.DropSpeed,
		EliminateTime:t.EliminateTime,
		TimeLast:t.TimeLast,
		Trigger:t.Trigger,
		Usepriority:t.Usepriority,
		Bornpriority:t.Bornpriority,
		CompositeEffect:t.CompositeEffect,
		PromptEffect:t.PromptEffect,
		ChoseEffect:t.ChoseEffect,
		TrailEffect:t.TrailEffect,
		ActiveEffect:t.ActiveEffect,
	}
}


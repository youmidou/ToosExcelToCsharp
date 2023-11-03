package cfg_go
/**
由 Cfg_Qchess.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Qchess struct{
	Qchess map[string]*Cfg_Qchess_Qchess_Item
}
type Cfg_Qchess_Qchess_Item struct {
   /** 棋子ID */
	Id int32 `json:"Id"`
   /** 棋子名称 */
	Name string `json:"Name"`
   /** 棋子类型 */
	Type int32 `json:"Type"`
   /** 棋子颜色 */
	Color int32 `json:"Color"`
   /** 特殊规则 */
	SpecialPawn int32 `json:"SpecialPawn"`
   /** 自身效果 */
	Effect int32 `json:"Effect"`
   /** 棋子预制体 */
	Prefab string `json:"Prefab"`
   /** 棋子模型碰撞体积
格式：x,y,z
万分比 */
	Cheesescale string `json:"Cheesescale"`
   /** 棋子移动速度 */
	MoveSpeed int32 `json:"MoveSpeed"`
   /** 棋子掉落速度 */
	DropSpeed int32 `json:"DropSpeed"`
   /** 棋子消除爆炸特效 */
	Trigger int32 `json:"Trigger"`
   /** 棋子使用优先级
（AI） */
	Usepriority int32 `json:"Usepriority"`
   /** 棋子合成优先级
（AI） */
	Bornpriority int32 `json:"Bornpriority"`
   /** 特殊棋子合成特效 */
	Compositeeffect int32 `json:"Compositeeffect"`
   /** 棋子提示特效（棋子本身） */
	Prompteffect int32 `json:"Prompteffect"`
   /** 棋子选中特效（棋子位置） */
	Choseeffect int32 `json:"Choseeffect"`
   /** 棋子拖尾特效 */
	Traileffect int32 `json:"Traileffect"`
   /** 激活特效（棋子本身） */
	Cheesactiveeffect int32 `json:"Cheesactiveeffect"`
}
func (t *Cfg_Qchess_Qchess_Item) Init(Id int32,Name string,Type int32,Color int32,SpecialPawn int32,Effect int32,Prefab string,Cheesescale string,MoveSpeed int32,DropSpeed int32,Trigger int32,Usepriority int32,Bornpriority int32,Compositeeffect int32,Prompteffect int32,Choseeffect int32,Traileffect int32,Cheesactiveeffect int32) {
	  t.Id = Id
	  t.Name = Name
	  t.Type = Type
	  t.Color = Color
	  t.SpecialPawn = SpecialPawn
	  t.Effect = Effect
	  t.Prefab = Prefab
	  t.Cheesescale = Cheesescale
	  t.MoveSpeed = MoveSpeed
	  t.DropSpeed = DropSpeed
	  t.Trigger = Trigger
	  t.Usepriority = Usepriority
	  t.Bornpriority = Bornpriority
	  t.Compositeeffect = Compositeeffect
	  t.Prompteffect = Prompteffect
	  t.Choseeffect = Choseeffect
	  t.Traileffect = Traileffect
	  t.Cheesactiveeffect = Cheesactiveeffect
	}
func (t *Cfg_Qchess_Qchess_Item) Clone() *Cfg_Qchess_Qchess_Item {
	return &Cfg_Qchess_Qchess_Item{
		Id:t.Id,
		Name:t.Name,
		Type:t.Type,
		Color:t.Color,
		SpecialPawn:t.SpecialPawn,
		Effect:t.Effect,
		Prefab:t.Prefab,
		Cheesescale:t.Cheesescale,
		MoveSpeed:t.MoveSpeed,
		DropSpeed:t.DropSpeed,
		Trigger:t.Trigger,
		Usepriority:t.Usepriority,
		Bornpriority:t.Bornpriority,
		Compositeeffect:t.Compositeeffect,
		Prompteffect:t.Prompteffect,
		Choseeffect:t.Choseeffect,
		Traileffect:t.Traileffect,
		Cheesactiveeffect:t.Cheesactiveeffect,
	}
}


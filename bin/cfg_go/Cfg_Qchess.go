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
   /** 棋子自身效果（1伤害，2回血） */
	Effect int32 `json:"Effect"`
   /** 棋子预制体ID */
	Prefabid int32 `json:"Prefabid"`
   /** 棋子模型碰撞体积
格式：x,y,z
万分比 */
	Cheesescale string `json:"Cheesescale"`
   /** 合成方式
 */
	Depotid int32 `json:"Depotid"`
   /** 单个特殊棋子爆炸的效果ID */
	Trigger int32 `json:"Trigger"`
   /** 棋子使用优先级
（AI） */
	Usepriority int32 `json:"Usepriority"`
   /** 棋子合成优先级
（AI） */
	Bornpriority int32 `json:"Bornpriority"`
   /** 特殊棋子合成特效（棋子本身） */
	Compositeeffect int32 `json:"Compositeeffect"`
   /** 棋子提示特效（棋子本身） */
	Prompteffect int32 `json:"Prompteffect"`
   /** 棋子选中特效（棋子位置） */
	Choseeffect int32 `json:"Choseeffect"`
   /** 棋子翻转特效（棋子位置） */
	Flipeffect int32 `json:"Flipeffect"`
   /** 通用合成中心高光特效（棋子本身 */
	Cheescompositeeffect int32 `json:"Cheescompositeeffect"`
   /** 通用合成棋盘格子表层高光特效（棋子位置） */
	Cheesbordgroweffect int32 `json:"Cheesbordgroweffect"`
   /** 激活特效排队（棋子本身） */
	Activewaiteffect int32 `json:"Activewaiteffect"`
   /** 通用参与合成的棋子的拖尾特效（棋子本身） */
	Cheesactivewaiteffect int32 `json:"Cheesactivewaiteffect"`
   /** 棋子拖尾特效（棋子本身） */
	Traileffect int32 `json:"Traileffect"`
   /** 激活特效（棋子本身） */
	Cheesactiveeffect int32 `json:"Cheesactiveeffect"`
}
func (t *Cfg_Qchess_Qchess_Item) Init(Id int32,Name string,Type int32,Color int32,Effect int32,Prefabid int32,Cheesescale string,Depotid int32,Trigger int32,Usepriority int32,Bornpriority int32,Compositeeffect int32,Prompteffect int32,Choseeffect int32,Flipeffect int32,Cheescompositeeffect int32,Cheesbordgroweffect int32,Activewaiteffect int32,Cheesactivewaiteffect int32,Traileffect int32,Cheesactiveeffect int32) {
	  t.Id = Id
	  t.Name = Name
	  t.Type = Type
	  t.Color = Color
	  t.Effect = Effect
	  t.Prefabid = Prefabid
	  t.Cheesescale = Cheesescale
	  t.Depotid = Depotid
	  t.Trigger = Trigger
	  t.Usepriority = Usepriority
	  t.Bornpriority = Bornpriority
	  t.Compositeeffect = Compositeeffect
	  t.Prompteffect = Prompteffect
	  t.Choseeffect = Choseeffect
	  t.Flipeffect = Flipeffect
	  t.Cheescompositeeffect = Cheescompositeeffect
	  t.Cheesbordgroweffect = Cheesbordgroweffect
	  t.Activewaiteffect = Activewaiteffect
	  t.Cheesactivewaiteffect = Cheesactivewaiteffect
	  t.Traileffect = Traileffect
	  t.Cheesactiveeffect = Cheesactiveeffect
	}
func (t *Cfg_Qchess_Qchess_Item) Clone() *Cfg_Qchess_Qchess_Item {
	return &Cfg_Qchess_Qchess_Item{
		Id:t.Id,
		Name:t.Name,
		Type:t.Type,
		Color:t.Color,
		Effect:t.Effect,
		Prefabid:t.Prefabid,
		Cheesescale:t.Cheesescale,
		Depotid:t.Depotid,
		Trigger:t.Trigger,
		Usepriority:t.Usepriority,
		Bornpriority:t.Bornpriority,
		Compositeeffect:t.Compositeeffect,
		Prompteffect:t.Prompteffect,
		Choseeffect:t.Choseeffect,
		Flipeffect:t.Flipeffect,
		Cheescompositeeffect:t.Cheescompositeeffect,
		Cheesbordgroweffect:t.Cheesbordgroweffect,
		Activewaiteffect:t.Activewaiteffect,
		Cheesactivewaiteffect:t.Cheesactivewaiteffect,
		Traileffect:t.Traileffect,
		Cheesactiveeffect:t.Cheesactiveeffect,
	}
}


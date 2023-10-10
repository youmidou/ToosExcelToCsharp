package ExcelConfig
/**
由 cfg_qchess.xlsx excel文件生成 ...
author:yh 
*/
type cfg_qchess struct{
Qchess map[string]*cfg_qchess_Qchess_Item
}
type cfg_qchess_Qchess_Item struct {
   /** 棋子ID */
	Id int32 
   /** 棋子名称 */
	Name string 
   /** 棋子类型 */
	Type int32 
   /** 棋子颜色 */
	Color int32 
   /** 棋子自身效果（1伤害，2回血） */
	Effect int32 
   /** 棋子预制体ID */
	Prefabid int32 
   /** 棋子模型碰撞体积
格式：x,y,z
万分比 */
	Cheesescale string 
   /** 合成方式
 */
	Depotid int32 
   /** 单个特殊棋子爆炸的效果ID */
	Trigger int32 
   /** 棋子使用优先级
（AI） */
	Usepriority int32 
   /** 棋子合成优先级
（AI） */
	Bornpriority int32 
   /** 特殊棋子合成特效（棋子本身） */
	Compositeeffect int32 
   /** 棋子提示特效（棋子本身） */
	Prompteffect int32 
   /** 棋子选中特效（棋子位置） */
	Choseeffect int32 
   /** 棋子翻转特效（棋子位置） */
	Flipeffect int32 
   /** 通用合成中心高光特效（棋子本身 */
	Cheescompositeeffect int32 
   /** 通用合成棋盘格子表层高光特效（棋子位置） */
	Cheesbordgroweffect int32 
   /** 激活特效排队（棋子本身） */
	Activewaiteffect int32 
   /** 通用参与合成的棋子的拖尾特效（棋子本身） */
	Cheesactivewaiteffect int32 
   /** 棋子拖尾特效（棋子本身） */
	Traileffect int32 
   /** 激活特效（棋子本身） */
	Cheesactiveeffect int32 
}
func (t *cfg_qchess_Qchess_Item) Init(Id int32,Name string,Type int32,Color int32,Effect int32,Prefabid int32,Cheesescale string,Depotid int32,Trigger int32,Usepriority int32,Bornpriority int32,Compositeeffect int32,Prompteffect int32,Choseeffect int32,Flipeffect int32,Cheescompositeeffect int32,Cheesbordgroweffect int32,Activewaiteffect int32,Cheesactivewaiteffect int32,Traileffect int32,Cheesactiveeffect int32) {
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


package cfg
/**
由 Cfg_Qchess.xlsx excel文件生成 ...
author:yh 
*/
using System.Collections.Generic;
namespace Hotfix.ExcelConfig
{
/**
由 Cfg_Qchess.xlsx excel文件生成 ...
author:yh 
*/
public class Cfg_Qchess{
	public static Dictionary<string,Cfg_Qchess_Qchess_Item> Qchess = new Dictionary<string,Cfg_Qchess_Qchess_Item>()
	{
		["1"] = new Cfg_Qchess_Qchess_Item("1","蓝色棋子","1","1","1","1","10000,10000,10000","","1","1","1","","1","1","1","1","1","1","1","1",""),
		["2"] = new Cfg_Qchess_Qchess_Item("2","绿色棋子","1","2","2","2","10000,10000,10000","","1","2","2","","2","2","2","2","2","2","2","2",""),
		["3"] = new Cfg_Qchess_Qchess_Item("3","红色棋子","1","3","2","3","10000,10000,10000","","1","3","3","","3","3","3","3","3","3","3","3",""),
		["4"] = new Cfg_Qchess_Qchess_Item("4","金色棋子","1","4","1","4","10000,10000,10000","","1","4","4","","4","4","4","4","4","4","4","4",""),
		["5"] = new Cfg_Qchess_Qchess_Item("5","紫色棋子","1","5","1","5","10000,10000,10000","","1","5","5","","5","5","5","5","5","5","5","5",""),
		["6"] = new Cfg_Qchess_Qchess_Item("6","冰冻棋子","6","0","","6","10000,10000,10000","","1","","","","","","","","","","","",""),
		["7"] = new Cfg_Qchess_Qchess_Item("7","不可破坏棋子","7","0","","7","10000,10000,10000","","1","","","","","","","","","","","",""),
	};

}
public class Cfg_Qchess_Qchess_Item
{
   /** 棋子ID */
	public int32 Id{ get; set; }
   /** 棋子名称 */
	public string Name{ get; set; }
   /** 棋子类型 */
	public int32 Type{ get; set; }
   /** 棋子颜色 */
	public int32 Color{ get; set; }
   /** 棋子自身效果（1伤害，2回血） */
	public int32 Effect{ get; set; }
   /** 棋子预制体ID */
	public int32 Prefabid{ get; set; }
   /** 棋子模型碰撞体积
格式：x,y,z
万分比 */
	public string Cheesescale{ get; set; }
   /** 合成方式
 */
	public int32 Depotid{ get; set; }
   /** 单个特殊棋子爆炸的效果ID */
	public int32 Trigger{ get; set; }
   /** 棋子使用优先级
（AI） */
	public int32 Usepriority{ get; set; }
   /** 棋子合成优先级
（AI） */
	public int32 Bornpriority{ get; set; }
   /** 特殊棋子合成特效（棋子本身） */
	public int32 Compositeeffect{ get; set; }
   /** 棋子提示特效（棋子本身） */
	public int32 Prompteffect{ get; set; }
   /** 棋子选中特效（棋子位置） */
	public int32 Choseeffect{ get; set; }
   /** 棋子翻转特效（棋子位置） */
	public int32 Flipeffect{ get; set; }
   /** 通用合成中心高光特效（棋子本身 */
	public int32 Cheescompositeeffect{ get; set; }
   /** 通用合成棋盘格子表层高光特效（棋子位置） */
	public int32 Cheesbordgroweffect{ get; set; }
   /** 激活特效排队（棋子本身） */
	public int32 Activewaiteffect{ get; set; }
   /** 通用参与合成的棋子的拖尾特效（棋子本身） */
	public int32 Cheesactivewaiteffect{ get; set; }
   /** 棋子拖尾特效（棋子本身） */
	public int32 Traileffect{ get; set; }
   /** 激活特效（棋子本身） */
	public int32 Cheesactiveeffect{ get; set; }
	public Cfg_Qchess_Qchess_Item(int32 Id,string Name,int32 Type,int32 Color,int32 Effect,int32 Prefabid,string Cheesescale,int32 Depotid,int32 Trigger,int32 Usepriority,int32 Bornpriority,int32 Compositeeffect,int32 Prompteffect,int32 Choseeffect,int32 Flipeffect,int32 Cheescompositeeffect,int32 Cheesbordgroweffect,int32 Activewaiteffect,int32 Cheesactivewaiteffect,int32 Traileffect,int32 Cheesactiveeffect)
	{
	  t.Id = Id;
	  t.Name = Name;
	  t.Type = Type;
	  t.Color = Color;
	  t.Effect = Effect;
	  t.Prefabid = Prefabid;
	  t.Cheesescale = Cheesescale;
	  t.Depotid = Depotid;
	  t.Trigger = Trigger;
	  t.Usepriority = Usepriority;
	  t.Bornpriority = Bornpriority;
	  t.Compositeeffect = Compositeeffect;
	  t.Prompteffect = Prompteffect;
	  t.Choseeffect = Choseeffect;
	  t.Flipeffect = Flipeffect;
	  t.Cheescompositeeffect = Cheescompositeeffect;
	  t.Cheesbordgroweffect = Cheesbordgroweffect;
	  t.Activewaiteffect = Activewaiteffect;
	  t.Cheesactivewaiteffect = Cheesactivewaiteffect;
	  t.Traileffect = Traileffect;
	  t.Cheesactiveeffect = Cheesactiveeffect;
	}
	public Cfg_Qchess_Qchess_Item Clone()
	{
		return new Cfg_Qchess_Qchess_Item(){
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
}


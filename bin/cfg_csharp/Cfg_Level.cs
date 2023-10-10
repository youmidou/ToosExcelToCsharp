package cfg
/**
由 Cfg_Level.xlsx excel文件生成 ...
author:yh 
*/
using System.Collections.Generic;
namespace Hotfix.ExcelConfig
{
/**
由 Cfg_Level.xlsx excel文件生成 ...
author:yh 
*/
public class Cfg_Level{
	public static Dictionary<string,Cfg_Level_Level_Item> Level = new Dictionary<string,Cfg_Level_Level_Item>()
	{
		["1"] = new Cfg_Level_Level_Item("1","1","0","1","","0","10000","500","100,100","100,0,100","1,2,3,4,5","1,2,3,4,5","7","7","1","1"),
		["2"] = new Cfg_Level_Level_Item("2","1","0","1","","0","10000","500","100,100","100,0,100","1,2,3,4,5","1,2,3,4,5","7","7","1","1"),
		["3"] = new Cfg_Level_Level_Item("3","1","0","1","","0","10000","500","100,100","100,0,100","1,2,3,4,5","1,2,3,4,5","7","7","1","1"),
		["4"] = new Cfg_Level_Level_Item("4","1","0","1","","0","10000","500","100,100","100,0,100","1,2,3,4,5","1,2,3,4,5","7","7","1","1"),
		["5"] = new Cfg_Level_Level_Item("5","1","0","1","","0","10000","500","100,100","100,0,100","1,2,3,4,5","1,2,3,4,5","7","7","1","1"),
	};

}
public class Cfg_Level_Level_Item
{
   /** ID:1~999999 */
	public int32 Id{ get; set; }
   /** 战斗模式 */
	public int32 Type{ get; set; }
   /** 奖杯数量 */
	public int32 Cup{ get; set; }
   /** 场景切片效果 */
	public int32 Pagesplit{ get; set; }
   /** 播放出场镜头 */
	public int32 Performance{ get; set; }
   /** 摄像机控制 */
	public int32 Controlcamera{ get; set; }
   /** 战斗时长 */
	public int32 Fighttime{ get; set; }
   /** 加时赛时长 */
	public int32 Overtime{ get; set; }
   /** 战场总格子大小 X宽度，y长度 */
	public string BattlefieldSize{ get; set; }
   /** 英雄生成坐标点 */
	public string Rolebuild{ get; set; }
   /** 棋盘配置 */
	public string Chess{ get; set; }
   /** 重置棋盘 */
	public string Chessreset{ get; set; }
   /** 棋盘高 */
	public int32 Chesshight{ get; set; }
   /** 棋盘宽 */
	public int32 Chesswidth{ get; set; }
   /** 棋盘资源 */
	public string Chessres{ get; set; }
   /** 背景音乐 */
	public string Music{ get; set; }
	public Cfg_Level_Level_Item(int32 Id,int32 Type,int32 Cup,int32 Pagesplit,int32 Performance,int32 Controlcamera,int32 Fighttime,int32 Overtime,string BattlefieldSize,string Rolebuild,string Chess,string Chessreset,int32 Chesshight,int32 Chesswidth,string Chessres,string Music)
	{
	  t.Id = Id;
	  t.Type = Type;
	  t.Cup = Cup;
	  t.Pagesplit = Pagesplit;
	  t.Performance = Performance;
	  t.Controlcamera = Controlcamera;
	  t.Fighttime = Fighttime;
	  t.Overtime = Overtime;
	  t.BattlefieldSize = BattlefieldSize;
	  t.Rolebuild = Rolebuild;
	  t.Chess = Chess;
	  t.Chessreset = Chessreset;
	  t.Chesshight = Chesshight;
	  t.Chesswidth = Chesswidth;
	  t.Chessres = Chessres;
	  t.Music = Music;
	}
	public Cfg_Level_Level_Item Clone()
	{
		return new Cfg_Level_Level_Item(){
			Id:t.Id,
			Type:t.Type,
			Cup:t.Cup,
			Pagesplit:t.Pagesplit,
			Performance:t.Performance,
			Controlcamera:t.Controlcamera,
			Fighttime:t.Fighttime,
			Overtime:t.Overtime,
			BattlefieldSize:t.BattlefieldSize,
			Rolebuild:t.Rolebuild,
			Chess:t.Chess,
			Chessreset:t.Chessreset,
			Chesshight:t.Chesshight,
			Chesswidth:t.Chesswidth,
			Chessres:t.Chessres,
			Music:t.Music,
		}
	}
}


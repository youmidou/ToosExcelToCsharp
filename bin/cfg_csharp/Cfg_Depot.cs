package cfg
/**
由 Cfg_Depot.xlsx excel文件生成 ...
author:yh 
*/
using System.Collections.Generic;
namespace Hotfix.ExcelConfig
{
/**
由 Cfg_Depot.xlsx excel文件生成 ...
author:yh 
*/
public class Cfg_Depot{
	public static Dictionary<string,Cfg_Depot_depot_Item> depot = new Dictionary<string,Cfg_Depot_depot_Item>()
	{
		["1"] = new Cfg_Depot_depot_Item("1","1","1","0,1,2","1"),
		["2"] = new Cfg_Depot_depot_Item("2","1","1","0,100,200","2"),
		["3"] = new Cfg_Depot_depot_Item("3","1","2","0,1,100,101","3"),
		["4"] = new Cfg_Depot_depot_Item("4","1","3","0,1,2,3","4"),
		["5"] = new Cfg_Depot_depot_Item("5","1","3","0,100,200,300","5"),
		["6"] = new Cfg_Depot_depot_Item("6","1","4","0,1,2,102,202","6"),
		["7"] = new Cfg_Depot_depot_Item("7","1","4","2,102,200,201,202","7"),
		["8"] = new Cfg_Depot_depot_Item("8","1","4","0,100,200,201,202","8"),
		["9"] = new Cfg_Depot_depot_Item("9","1","4","0,1,2,100,200","9"),
		["10"] = new Cfg_Depot_depot_Item("10","1","4","0,1,2,101,201","10"),
		["11"] = new Cfg_Depot_depot_Item("11","1","4","1,101,200,201,202","11"),
		["12"] = new Cfg_Depot_depot_Item("12","1","4","0,100,101,102,200","12"),
		["13"] = new Cfg_Depot_depot_Item("13","1","4","2,100,101,102,202","13"),
		["14"] = new Cfg_Depot_depot_Item("14","1","4","1,100,101,102,201","14"),
		["15"] = new Cfg_Depot_depot_Item("15","1","5","0,1,2,3,4","15"),
		["16"] = new Cfg_Depot_depot_Item("16","1","5","0,100,200,300,400","16"),
	};

}
public class Cfg_Depot_depot_Item
{
   /** 主键 */
	public int32 Id{ get; set; }
   /** 消除库类型 */
	public int32 Detype{ get; set; }
   /** 消除类型 */
	public int32 DispelType{ get; set; }
   /** 棋子坐标 */
	public string Coordinate{ get; set; }
   /** 合成优先级 */
	public int32 Priority{ get; set; }
	public Cfg_Depot_depot_Item(int32 Id,int32 Detype,int32 DispelType,string Coordinate,int32 Priority)
	{
	  t.Id = Id;
	  t.Detype = Detype;
	  t.DispelType = DispelType;
	  t.Coordinate = Coordinate;
	  t.Priority = Priority;
	}
	public Cfg_Depot_depot_Item Clone()
	{
		return new Cfg_Depot_depot_Item(){
			Id:t.Id,
			Detype:t.Detype,
			DispelType:t.DispelType,
			Coordinate:t.Coordinate,
			Priority:t.Priority,
		}
	}
}


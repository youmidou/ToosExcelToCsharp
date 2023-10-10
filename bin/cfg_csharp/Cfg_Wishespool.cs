package cfg
/**
由 Cfg_Wishespool.xlsx excel文件生成 ...
author:yh 
*/
using System.Collections.Generic;
namespace Hotfix.ExcelConfig
{
/**
由 Cfg_Wishespool.xlsx excel文件生成 ...
author:yh 
*/
public class Cfg_Wishespool{
	public static Dictionary<string,Cfg_Wishespool_Wishespool_Item> Wishespool = new Dictionary<string,Cfg_Wishespool_Wishespool_Item>()
	{
		["1"] = new Cfg_Wishespool_Wishespool_Item("1","1","1","1001,10;1002,10;1003,10;1004,10;1005,10"),
		["2"] = new Cfg_Wishespool_Wishespool_Item("2","2","1","1001,10;1002,10;1003,10;1004,10;1005,11"),
		["3"] = new Cfg_Wishespool_Wishespool_Item("3","3","1","1001,10;1002,10;1003,10;1004,10;1005,12"),
		["4"] = new Cfg_Wishespool_Wishespool_Item("4","1","2","1001,10;1002,10;1003,10;1004,10;1005,13"),
		["5"] = new Cfg_Wishespool_Wishespool_Item("5","2","2","1001,10;1002,10;1003,10;1004,10;1005,14"),
		["6"] = new Cfg_Wishespool_Wishespool_Item("6","3","2","1001,10;1002,10;1003,10;1004,10;1005,15"),
		["7"] = new Cfg_Wishespool_Wishespool_Item("7","1","3","1001,10;1002,10;1003,10;1004,10;1005,16"),
		["8"] = new Cfg_Wishespool_Wishespool_Item("8","2","3","1001,10;1002,10;1003,10;1004,10;1005,17"),
	};

}
public class Cfg_Wishespool_Wishespool_Item
{
   /** 主键id */
	public int32 Id{ get; set; }
   /** 英雄等级 */
	public int32 Level{ get; set; }
   /** 祝福类型 */
	public int32 WishesType{ get; set; }
   /** 祝福池 */
	public string WishesPool{ get; set; }
	public Cfg_Wishespool_Wishespool_Item(int32 Id,int32 Level,int32 WishesType,string WishesPool)
	{
	  t.Id = Id;
	  t.Level = Level;
	  t.WishesType = WishesType;
	  t.WishesPool = WishesPool;
	}
	public Cfg_Wishespool_Wishespool_Item Clone()
	{
		return new Cfg_Wishespool_Wishespool_Item(){
			Id:t.Id,
			Level:t.Level,
			WishesType:t.WishesType,
			WishesPool:t.WishesPool,
		}
	}
}


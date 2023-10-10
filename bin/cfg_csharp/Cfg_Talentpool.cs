package cfg
/**
由 Cfg_Talentpool.xlsx excel文件生成 ...
author:yh 
*/
using System.Collections.Generic;
namespace Hotfix.ExcelConfig
{
/**
由 Cfg_Talentpool.xlsx excel文件生成 ...
author:yh 
*/
public class Cfg_Talentpool{
	public static Dictionary<string,Cfg_Talentpool_Talentpool_Item> Talentpool = new Dictionary<string,Cfg_Talentpool_Talentpool_Item>()
	{
		["1"] = new Cfg_Talentpool_Talentpool_Item("1","1","1","6001,10;6002,10;6003,10;6004,10;6005,10"),
		["2"] = new Cfg_Talentpool_Talentpool_Item("2","2","1","6001,10;6002,10;6003,10;6004,10;6005,11"),
		["3"] = new Cfg_Talentpool_Talentpool_Item("3","3","1","6001,10;6002,10;6003,10;6004,10;6005,12"),
		["4"] = new Cfg_Talentpool_Talentpool_Item("4","4","1","6001,10;6002,10;6003,10;6004,10;6005,13"),
		["5"] = new Cfg_Talentpool_Talentpool_Item("5","1","2","6001,10;6002,10;6003,10;6004,10;6005,14"),
		["6"] = new Cfg_Talentpool_Talentpool_Item("6","2","2","6001,10;6002,10;6003,10;6004,10;6005,15"),
		["7"] = new Cfg_Talentpool_Talentpool_Item("7","3","2","6001,10;6002,10;6003,10;6004,10;6005,16"),
		["8"] = new Cfg_Talentpool_Talentpool_Item("8","4","2","6001,10;6002,10;6003,10;6004,10;6005,17"),
		["8"] = new Cfg_Talentpool_Talentpool_Item("8","2","3","6001,10;6002,10;6003,10;6004,10;6005,18"),
	};

}
public class Cfg_Talentpool_Talentpool_Item
{
   /** 主键id */
	public int32 Id{ get; set; }
   /** 英雄等级 */
	public int32 Level{ get; set; }
   /** 天赋类型 */
	public int32 TalentType{ get; set; }
   /** 天赋池 */
	public string TalentPool{ get; set; }
	public Cfg_Talentpool_Talentpool_Item(int32 Id,int32 Level,int32 TalentType,string TalentPool)
	{
	  t.Id = Id;
	  t.Level = Level;
	  t.TalentType = TalentType;
	  t.TalentPool = TalentPool;
	}
	public Cfg_Talentpool_Talentpool_Item Clone()
	{
		return new Cfg_Talentpool_Talentpool_Item(){
			Id:t.Id,
			Level:t.Level,
			TalentType:t.TalentType,
			TalentPool:t.TalentPool,
		}
	}
}


package cfg
/**
由 Cfg_Damagecalculation.xlsx excel文件生成 ...
author:yh 
*/
using System.Collections.Generic;
namespace Hotfix.ExcelConfig
{
/**
由 Cfg_Damagecalculation.xlsx excel文件生成 ...
author:yh 
*/
public class Cfg_Damagecalculation{
	public static Dictionary<string,Cfg_Damagecalculation_Damage_Item> Damage = new Dictionary<string,Cfg_Damagecalculation_Damage_Item>()
	{
		["1"] = new Cfg_Damagecalculation_Damage_Item("1","1","1","1"),
		["2"] = new Cfg_Damagecalculation_Damage_Item("2","1","2","1"),
		["3"] = new Cfg_Damagecalculation_Damage_Item("3","1","3","2"),
		["4"] = new Cfg_Damagecalculation_Damage_Item("4","1","4","2"),
		["5"] = new Cfg_Damagecalculation_Damage_Item("5","2","1","2"),
		["6"] = new Cfg_Damagecalculation_Damage_Item("6","2","2","1"),
		["7"] = new Cfg_Damagecalculation_Damage_Item("7","2","3","1"),
	};

}
public class Cfg_Damagecalculation_Damage_Item
{
   /** 主键id */
	public int32 Id{ get; set; }
   /** 消除类型 */
	public int32 EliminaTionType{ get; set; }
   /** 棋子颜色 */
	public int32 Color{ get; set; }
   /** 结算类型 */
	public int32 DamageType{ get; set; }
	public Cfg_Damagecalculation_Damage_Item(int32 Id,int32 EliminaTionType,int32 Color,int32 DamageType)
	{
	  t.Id = Id;
	  t.EliminaTionType = EliminaTionType;
	  t.Color = Color;
	  t.DamageType = DamageType;
	}
	public Cfg_Damagecalculation_Damage_Item Clone()
	{
		return new Cfg_Damagecalculation_Damage_Item(){
			Id:t.Id,
			EliminaTionType:t.EliminaTionType,
			Color:t.Color,
			DamageType:t.DamageType,
		}
	}
}


package cfg
/**
由 Cfg_Resoure.xlsx excel文件生成 ...
author:yh 
*/
using System.Collections.Generic;
namespace Hotfix.ExcelConfig
{
/**
由 Cfg_Resoure.xlsx excel文件生成 ...
author:yh 
*/
public class Cfg_Resoure{
	public static Dictionary<string,Cfg_Resoure_Resoure_Item> Resoure = new Dictionary<string,Cfg_Resoure_Resoure_Item>()
	{
		["1"] = new Cfg_Resoure_Resoure_Item("1","xxxx.prefab","1","英雄1"),
		["2"] = new Cfg_Resoure_Resoure_Item("2","xxxx.prefab","1","英雄2"),
		["3"] = new Cfg_Resoure_Resoure_Item("3","xxxx.prefab","1","英雄3"),
		["4"] = new Cfg_Resoure_Resoure_Item("4","xxxx.prefab","1","英雄4"),
		["5"] = new Cfg_Resoure_Resoure_Item("5","xxxx.prefab","1","英雄5"),
		["6"] = new Cfg_Resoure_Resoure_Item("6","xxxx.prefab","1","英雄6"),
		["7"] = new Cfg_Resoure_Resoure_Item("7","xxxx.prefab","1","英雄7"),
		["8"] = new Cfg_Resoure_Resoure_Item("8","xxxx.prefab","1","英雄8"),
		["9"] = new Cfg_Resoure_Resoure_Item("9","xxxx.prefab","1","英雄9"),
		["10"] = new Cfg_Resoure_Resoure_Item("10","xxxx.prefab","1","英雄10"),
	};

}
public class Cfg_Resoure_Resoure_Item
{
   /** 唯一值 */
	public int32 Id{ get; set; }
   /** 资源预制体 */
	public string Prefab{ get; set; }
   /** 缩放比列 */
	public float64 Scale{ get; set; }
   /** 名称 */
	public string Name{ get; set; }
	public Cfg_Resoure_Resoure_Item(int32 Id,string Prefab,float64 Scale,string Name)
	{
	  t.Id = Id;
	  t.Prefab = Prefab;
	  t.Scale = Scale;
	  t.Name = Name;
	}
	public Cfg_Resoure_Resoure_Item Clone()
	{
		return new Cfg_Resoure_Resoure_Item(){
			Id:t.Id,
			Prefab:t.Prefab,
			Scale:t.Scale,
			Name:t.Name,
		}
	}
}


package cfg
/**
由 Cfg_Name.xlsx excel文件生成 ...
author:yh 
*/
using System.Collections.Generic;
namespace Hotfix.ExcelConfig
{
/**
由 Cfg_Name.xlsx excel文件生成 ...
author:yh 
*/
public class Cfg_Name{
	public static Dictionary<string,Cfg_Name_Name_Item> Name = new Dictionary<string,Cfg_Name_Name_Item>()
	{
		["1"] = new Cfg_Name_Name_Item("1","暗影疾风","1001.png"),
		["2"] = new Cfg_Name_Name_Item("2","赤焰烈火","1001.png"),
		["3"] = new Cfg_Name_Name_Item("3","幽灵之影","1001.png"),
		["4"] = new Cfg_Name_Name_Item("4","烈焰之怒","1001.png"),
	};

}
public class Cfg_Name_Name_Item
{
   /** 主键 */
	public int32 Id{ get; set; }
   /** 名字 */
	public string Name{ get; set; }
   /** 头像 */
	public string Icon{ get; set; }
	public Cfg_Name_Name_Item(int32 Id,string Name,string Icon)
	{
	  t.Id = Id;
	  t.Name = Name;
	  t.Icon = Icon;
	}
	public Cfg_Name_Name_Item Clone()
	{
		return new Cfg_Name_Name_Item(){
			Id:t.Id,
			Name:t.Name,
			Icon:t.Icon,
		}
	}
}


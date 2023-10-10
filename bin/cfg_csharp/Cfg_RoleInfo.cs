package cfg
/**
由 Cfg_RoleInfo.xlsx excel文件生成 ...
author:yh 
*/
using System.Collections.Generic;
namespace Hotfix.ExcelConfig
{
/**
由 Cfg_RoleInfo.xlsx excel文件生成 ...
author:yh 
*/
public class Cfg_RoleInfo{
	public static Dictionary<string,Cfg_RoleInfo_RoleInfo_Item> RoleInfo = new Dictionary<string,Cfg_RoleInfo_RoleInfo_Item>()
	{
		["1"] = new Cfg_RoleInfo_RoleInfo_Item("1","任务","","46_11100033","100","10","0.8","2"),
		["2"] = new Cfg_RoleInfo_RoleInfo_Item("2","时间","Fighter","46_11100033","100","10","0.8","2"),
		["3"] = new Cfg_RoleInfo_RoleInfo_Item("3","第A点","Fighter","46_11100033","100","10","0.8","2"),
		["200"] = new Cfg_RoleInfo_RoleInfo_Item("200","wawa","Fighter","46_11100033","","","",""),
		["300"] = new Cfg_RoleInfo_RoleInfo_Item("300","biuniu","Fighter","46_11100033","","","",""),
		["55"] = new Cfg_RoleInfo_RoleInfo_Item("55","","","","","","0.8",""),
	};

}
public class Cfg_RoleInfo_RoleInfo_Item
{
   /** ID:1~999999 */
	public string id{ get; set; }
   /** 角色名 */
	public string name{ get; set; }
   /** 模型配置路径 */
	public string model{ get; set; }
   /** 图标名 */
	public string icon{ get; set; }
   /** 初始血量 */
	public string hp{ get; set; }
   /** 转身速度 */
	public string roundSpeed{ get; set; }
   /** 行走速度 */
	public float64 walkSpeed{ get; set; }
   /** 跑步速度 */
	public string runSpeed{ get; set; }
	public Cfg_RoleInfo_RoleInfo_Item(string id,string name,string model,string icon,string hp,string roundSpeed,float64 walkSpeed,string runSpeed)
	{
	  t.id = id;
	  t.name = name;
	  t.model = model;
	  t.icon = icon;
	  t.hp = hp;
	  t.roundSpeed = roundSpeed;
	  t.walkSpeed = walkSpeed;
	  t.runSpeed = runSpeed;
	}
	public Cfg_RoleInfo_RoleInfo_Item Clone()
	{
		return new Cfg_RoleInfo_RoleInfo_Item(){
			id:t.id,
			name:t.name,
			model:t.model,
			icon:t.icon,
			hp:t.hp,
			roundSpeed:t.roundSpeed,
			walkSpeed:t.walkSpeed,
			runSpeed:t.runSpeed,
		}
	}
}


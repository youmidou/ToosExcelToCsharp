package cfg
/**
由 Cfg_Grade.xlsx excel文件生成 ...
author:yh 
*/
using System.Collections.Generic;
namespace Hotfix.ExcelConfig
{
/**
由 Cfg_Grade.xlsx excel文件生成 ...
author:yh 
*/
public class Cfg_Grade{
	public static Dictionary<string,Cfg_Grade_Grade_Item> Grade = new Dictionary<string,Cfg_Grade_Grade_Item>()
	{
		["1"] = new Cfg_Grade_Grade_Item("1","0","0","0","1"),
		["2"] = new Cfg_Grade_Grade_Item("2","1","40","1","1"),
		["3"] = new Cfg_Grade_Grade_Item("3","2","100","2","1.2"),
		["4"] = new Cfg_Grade_Grade_Item("4","3","200","1","1.2"),
		["5"] = new Cfg_Grade_Grade_Item("5","4","360","2","1.5"),
		["6"] = new Cfg_Grade_Grade_Item("6","5","600","2","1.5"),
		["7"] = new Cfg_Grade_Grade_Item("7","6","1000","2","2"),
		["8"] = new Cfg_Grade_Grade_Item("8","7","1800","2","2"),
	};

	public static Dictionary<string,Cfg_Grade_RoleInfo_Item> RoleInfo = new Dictionary<string,Cfg_Grade_RoleInfo_Item>()
	{
		["1"] = new Cfg_Grade_RoleInfo_Item("1","任务","","46_11100033","100","10","0.8","2"),
		["2"] = new Cfg_Grade_RoleInfo_Item("2","时间","Fighter","46_11100033","100","10","0.8","2"),
		["3"] = new Cfg_Grade_RoleInfo_Item("3","第A点","Fighter","46_11100033","100","10","0.8","2"),
		["200"] = new Cfg_Grade_RoleInfo_Item("200","wawa","Fighter","46_11100033","","","",""),
		["300"] = new Cfg_Grade_RoleInfo_Item("300","biuniu","Fighter","46_11100033","","","",""),
		["55"] = new Cfg_Grade_RoleInfo_Item("55","","","","","","0.8",""),
	};

}
public class Cfg_Grade_Grade_Item
{
   /** 唯一值 */
	public int32 Id{ get; set; }
   /** 等级 */
	public int32 Rank{ get; set; }
   /** 积分 */
	public int32 Score{ get; set; }
   /** 池子类型：1祝福，2天赋 */
	public int32 Pondtype{ get; set; }
   /** 战斗角色模型缩放 */
	public float64 RoleScale{ get; set; }
	public Cfg_Grade_Grade_Item(int32 Id,int32 Rank,int32 Score,int32 Pondtype,float64 RoleScale)
	{
	  t.Id = Id;
	  t.Rank = Rank;
	  t.Score = Score;
	  t.Pondtype = Pondtype;
	  t.RoleScale = RoleScale;
	}
	public Cfg_Grade_Grade_Item Clone()
	{
		return new Cfg_Grade_Grade_Item(){
			Id:t.Id,
			Rank:t.Rank,
			Score:t.Score,
			Pondtype:t.Pondtype,
			RoleScale:t.RoleScale,
		}
	}
}

public class Cfg_Grade_RoleInfo_Item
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
	public Cfg_Grade_RoleInfo_Item(string id,string name,string model,string icon,string hp,string roundSpeed,float64 walkSpeed,string runSpeed)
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
	public Cfg_Grade_RoleInfo_Item Clone()
	{
		return new Cfg_Grade_RoleInfo_Item(){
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


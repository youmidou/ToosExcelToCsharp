using System.Collections.Generic;
public class roleInfo{
	public static Dictionary<string,RoleInfo_Item> RoleInfo = new Dictionary<string,RoleInfo_Item>()
	{
		["1"] = new RoleInfo_Item("1","任务","","46_11100033","100","10",0.8f,"2"),
		["2"] = new RoleInfo_Item("2","时间","Fighter","46_11100033","100","10",0.8f,"2"),
		["3"] = new RoleInfo_Item("3","第A点","Fighter","46_11100033","100","10",0.8f,"2"),
		["200"] = new RoleInfo_Item("200","wawa","Fighter","46_11100033","","",0f,""),
		["300"] = new RoleInfo_Item("300","biuniu","Fighter","46_11100033","","",0f,""),
		["55"] = new RoleInfo_Item("55","","","","","",0.8f,""),
	};
}
public class RoleInfo_Item
{
	public string id;//ID:1~999999
	public string name;//角色名
	public string model;//模型配置路径
	public string icon;//图标名
	public string hp;//初始血量
	public string roundSpeed;//转身速度
	public float walkSpeed;//行走速度
	public string runSpeed;//跑步速度
	public RoleInfo_Item(string id,string name,string model,string icon,string hp,string roundSpeed,float walkSpeed,string runSpeed)
	{
	  this.id = id;
	  this.name = name;
	  this.model = model;
	  this.icon = icon;
	  this.hp = hp;
	  this.roundSpeed = roundSpeed;
	  this.walkSpeed = walkSpeed;
	  this.runSpeed = runSpeed;
	}
}


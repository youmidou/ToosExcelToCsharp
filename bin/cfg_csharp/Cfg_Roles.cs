package cfg
/**
由 Cfg_Roles.xlsx excel文件生成 ...
author:yh 
*/
using System.Collections.Generic;
namespace Hotfix.ExcelConfig
{
/**
由 Cfg_Roles.xlsx excel文件生成 ...
author:yh 
*/
public class Cfg_Roles{
	public static Dictionary<string,Cfg_Roles_Role_Item> Role = new Dictionary<string,Cfg_Roles_Role_Item>()
	{
		["1"] = new Cfg_Roles_Role_Item("1","1","1","1","火龙1","UI_Card_Head_21120","1","10000","10001","10001","1,100;2,5;3,10","0,10","15,15","0","0,5185,0","2,1","1,2,3","1,2,3","50","0","0"),
		["2"] = new Cfg_Roles_Role_Item("2","1","1","1","火龙2","UI_Card_Head_21120","2","10000","10001","10001","1,100;2,5;3,10","0,10","30,15","1","0,7600,0","2,1","1,2,3","1,2,3","50","0","0"),
	};

}
public class Cfg_Roles_Role_Item
{
   /** 主键 */
	public int32 Id{ get; set; }
   /** 角色资源 */
	public int32 Prefab{ get; set; }
   /** 展示模型 */
	public string Show{ get; set; }
   /** 角色初始等级 */
	public int32 Level{ get; set; }
   /** 名称 */
	public string Name{ get; set; }
   /** 头像 */
	public string Head{ get; set; }
   /** 角色品质 */
	public int32 Quality{ get; set; }
   /** 模型比列 */
	public int32 Modelsize{ get; set; }
   /** 升级特效 */
	public int32 Levelupeffect{ get; set; }
   /** 死亡特效 */
	public int32 Dieeffect{ get; set; }
   /** 角色属性 */
	public string Property{ get; set; }
   /** 我方血条偏移(x,y) */
	public string Bloodline{ get; set; }
   /** 血条长度 */
	public string Bloodlength{ get; set; }
   /** 角色类型 */
	public int32 Roletype{ get; set; }
   /** 角色伤害检测范围 */
	public string Detect{ get; set; }
   /** 主动技能 */
	public string Skill{ get; set; }
   /** 攻击表情 */
	public string Atkexpress{ get; set; }
   /** 受击表情 */
	public string Hitexpress{ get; set; }
   /** 血条闪烁血量值 */
	public string Flickehp{ get; set; }
   /** 购买角色花费金币数 */
	public int32 Buy{ get; set; }
   /** 角色激活奖杯数量 */
	public int32 Activation{ get; set; }
	public Cfg_Roles_Role_Item(int32 Id,int32 Prefab,string Show,int32 Level,string Name,string Head,int32 Quality,int32 Modelsize,int32 Levelupeffect,int32 Dieeffect,string Property,string Bloodline,string Bloodlength,int32 Roletype,string Detect,string Skill,string Atkexpress,string Hitexpress,string Flickehp,int32 Buy,int32 Activation)
	{
	  t.Id = Id;
	  t.Prefab = Prefab;
	  t.Show = Show;
	  t.Level = Level;
	  t.Name = Name;
	  t.Head = Head;
	  t.Quality = Quality;
	  t.Modelsize = Modelsize;
	  t.Levelupeffect = Levelupeffect;
	  t.Dieeffect = Dieeffect;
	  t.Property = Property;
	  t.Bloodline = Bloodline;
	  t.Bloodlength = Bloodlength;
	  t.Roletype = Roletype;
	  t.Detect = Detect;
	  t.Skill = Skill;
	  t.Atkexpress = Atkexpress;
	  t.Hitexpress = Hitexpress;
	  t.Flickehp = Flickehp;
	  t.Buy = Buy;
	  t.Activation = Activation;
	}
	public Cfg_Roles_Role_Item Clone()
	{
		return new Cfg_Roles_Role_Item(){
			Id:t.Id,
			Prefab:t.Prefab,
			Show:t.Show,
			Level:t.Level,
			Name:t.Name,
			Head:t.Head,
			Quality:t.Quality,
			Modelsize:t.Modelsize,
			Levelupeffect:t.Levelupeffect,
			Dieeffect:t.Dieeffect,
			Property:t.Property,
			Bloodline:t.Bloodline,
			Bloodlength:t.Bloodlength,
			Roletype:t.Roletype,
			Detect:t.Detect,
			Skill:t.Skill,
			Atkexpress:t.Atkexpress,
			Hitexpress:t.Hitexpress,
			Flickehp:t.Flickehp,
			Buy:t.Buy,
			Activation:t.Activation,
		}
	}
}


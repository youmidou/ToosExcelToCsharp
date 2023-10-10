package cfg
/**
由 Cfg_Effect.xlsx excel文件生成 ...
author:yh 
*/
using System.Collections.Generic;
namespace Hotfix.ExcelConfig
{
/**
由 Cfg_Effect.xlsx excel文件生成 ...
author:yh 
*/
public class Cfg_Effect{
	public static Dictionary<string,Cfg_Effect_Effect_Item> Effect = new Dictionary<string,Cfg_Effect_Effect_Item>()
	{
		["1"] = new Cfg_Effect_Effect_Item("1","Effect/Skill_Eff/Prefab/Eff_Skill_ArcherPutten.prefab","弓箭","0","0","","1"),
		["2"] = new Cfg_Effect_Effect_Item("2","Effect/Skill_Eff/Prefab/Eff_Skill_Dragon_Bullet.prefab","神兵火球攻击","0","0","","1"),
		["3"] = new Cfg_Effect_Effect_Item("3","Effect/Skill_Eff/Prefab/Eff_Skill_Dragon_Bullet.prefab","魔兵冰弹攻击","0","0","","1"),
		["4"] = new Cfg_Effect_Effect_Item("4","Effect/Skill_Eff/Prefab/Eff_Skill_Dragon_Bullet.prefab","火球术特效","0","0","","1"),
	};

}
public class Cfg_Effect_Effect_Item
{
   /** 主键 */
	public int32 Id{ get; set; }
   /** 特效资源 */
	public string Effectres{ get; set; }
   /** 特效名称 */
	public string Des{ get; set; }
   /** 特效持续时间 */
	public int32 Time{ get; set; }
   /** 特效挂点 */
	public int32 Node{ get; set; }
   /** 延迟播放时间 */
	public int32 Delay{ get; set; }
   /** 缩放系数 */
	public float64 Scel{ get; set; }
	public Cfg_Effect_Effect_Item(int32 Id,string Effectres,string Des,int32 Time,int32 Node,int32 Delay,float64 Scel)
	{
	  t.Id = Id;
	  t.Effectres = Effectres;
	  t.Des = Des;
	  t.Time = Time;
	  t.Node = Node;
	  t.Delay = Delay;
	  t.Scel = Scel;
	}
	public Cfg_Effect_Effect_Item Clone()
	{
		return new Cfg_Effect_Effect_Item(){
			Id:t.Id,
			Effectres:t.Effectres,
			Des:t.Des,
			Time:t.Time,
			Node:t.Node,
			Delay:t.Delay,
			Scel:t.Scel,
		}
	}
}


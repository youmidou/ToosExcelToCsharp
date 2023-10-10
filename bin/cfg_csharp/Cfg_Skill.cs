package cfg
/**
由 Cfg_Skill.xlsx excel文件生成 ...
author:yh 
*/
using System.Collections.Generic;
namespace Hotfix.ExcelConfig
{
/**
由 Cfg_Skill.xlsx excel文件生成 ...
author:yh 
*/
public class Cfg_Skill{
	public static Dictionary<string,Cfg_Skill_Skill_Item> Skill = new Dictionary<string,Cfg_Skill_Skill_Item>()
	{
		["1001"] = new Cfg_Skill_Skill_Item("1001","火龙普攻","atk1","9000","","1","1","1","buttle.prefab","1000","100","0","1001"),
		["1002"] = new Cfg_Skill_Skill_Item("1002","火龙大招","atk2","9000","","1","1","1","buttle.prefab","1000","100","1","1001"),
		["1003"] = new Cfg_Skill_Skill_Item("1003","射手普攻","atk1","9000","","1","1","1","buttle.prefab","1000","100","0","1001"),
		["1004"] = new Cfg_Skill_Skill_Item("1004","射手大招","atk2","9000","","1","1","1","buttle.prefab","1000","100","1","1001"),
	};

	public static Dictionary<string,Cfg_Skill_Skilleffect_Item> Skilleffect = new Dictionary<string,Cfg_Skill_Skilleffect_Item>()
	{
		["1"] = new Cfg_Skill_Skilleffect_Item("1","2","1","10000","10011","1",""),
		["2"] = new Cfg_Skill_Skilleffect_Item("2","2","1","10000","10011","1",""),
		["3"] = new Cfg_Skill_Skilleffect_Item("3","2","1","10000","10011","1",""),
		["4"] = new Cfg_Skill_Skilleffect_Item("4","2","1","10000","10011","1",""),
	};

}
public class Cfg_Skill_Skilleffect_Item
{
   /** 主键 */
	public int32 Id{ get; set; }
   /** 效果目标 */
	public int32 Target{ get; set; }
   /** 效果类型 */
	public int32 EffectType{ get; set; }
   /** 具体数值 */
	public int32 Value{ get; set; }
   /** 受击特效 */
	public int32 HitEffect{ get; set; }
   /** 受击挂点 */
	public int32 HitPoint{ get; set; }
   /** 受击音效 */
	public string Hitsound{ get; set; }
	public Cfg_Skill_Skilleffect_Item(int32 Id,int32 Target,int32 EffectType,int32 Value,int32 HitEffect,int32 HitPoint,string Hitsound)
	{
	  t.Id = Id;
	  t.Target = Target;
	  t.EffectType = EffectType;
	  t.Value = Value;
	  t.HitEffect = HitEffect;
	  t.HitPoint = HitPoint;
	  t.Hitsound = Hitsound;
	}
	public Cfg_Skill_Skilleffect_Item Clone()
	{
		return new Cfg_Skill_Skilleffect_Item(){
			Id:t.Id,
			Target:t.Target,
			EffectType:t.EffectType,
			Value:t.Value,
			HitEffect:t.HitEffect,
			HitPoint:t.HitPoint,
			Hitsound:t.Hitsound,
		}
	}
}

public class Cfg_Skill_Skill_Item
{
   /** 主键id */
	public int32 Id{ get; set; }
   /** 技能名称 */
	public string Skillname{ get; set; }
   /** 技能动作 */
	public string Skillaction{ get; set; }
   /** 攻击距离 */
	public int32 Atkrange{ get; set; }
   /** 技能CD */
	public int32 Skill{ get; set; }
   /** 攻击目标 */
	public int32 Target{ get; set; }
   /** 攻击范围 */
	public int32 Range{ get; set; }
   /** 是否有子弹 */
	public int32 Bullet{ get; set; }
   /** 子弹预制件 */
	public string Prefab{ get; set; }
   /** 子弹移动速度 */
	public int32 Speed{ get; set; }
   /** 动作持续时间 */
	public int32 Actiontime{ get; set; }
   /** 技能释放是否播放动画 */
	public int32 Action{ get; set; }
   /** 技能效果 */
	public int32 Effect{ get; set; }
	public Cfg_Skill_Skill_Item(int32 Id,string Skillname,string Skillaction,int32 Atkrange,int32 Skill,int32 Target,int32 Range,int32 Bullet,string Prefab,int32 Speed,int32 Actiontime,int32 Action,int32 Effect)
	{
	  t.Id = Id;
	  t.Skillname = Skillname;
	  t.Skillaction = Skillaction;
	  t.Atkrange = Atkrange;
	  t.Skill = Skill;
	  t.Target = Target;
	  t.Range = Range;
	  t.Bullet = Bullet;
	  t.Prefab = Prefab;
	  t.Speed = Speed;
	  t.Actiontime = Actiontime;
	  t.Action = Action;
	  t.Effect = Effect;
	}
	public Cfg_Skill_Skill_Item Clone()
	{
		return new Cfg_Skill_Skill_Item(){
			Id:t.Id,
			Skillname:t.Skillname,
			Skillaction:t.Skillaction,
			Atkrange:t.Atkrange,
			Skill:t.Skill,
			Target:t.Target,
			Range:t.Range,
			Bullet:t.Bullet,
			Prefab:t.Prefab,
			Speed:t.Speed,
			Actiontime:t.Actiontime,
			Action:t.Action,
			Effect:t.Effect,
		}
	}
}


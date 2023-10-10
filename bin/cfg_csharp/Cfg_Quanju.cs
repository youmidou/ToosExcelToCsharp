package cfg
/**
由 Cfg_Quanju.xlsx excel文件生成 ...
author:yh 
*/
using System.Collections.Generic;
namespace Hotfix.ExcelConfig
{
/**
由 Cfg_Quanju.xlsx excel文件生成 ...
author:yh 
*/
public class Cfg_Quanju{
	public static Dictionary<string,Cfg_Quanju_Quanju_Item> Quanju = new Dictionary<string,Cfg_Quanju_Quanju_Item>()
	{
		["1"] = new Cfg_Quanju_Quanju_Item("1","1","1","1.5","7","8","8","3000","2","1,10;2,10;3,10;4,10","800"),
	};

}
public class Cfg_Quanju_Quanju_Item
{
   /** 唯一值 */
	public int32 Id{ get; set; }
   /** 消除单个棋子积分值 */
	public int32 Score{ get; set; }
   /** 伤害棋子造成伤害值 */
	public int32 Damage{ get; set; }
   /** 生命棋子恢复生命值 */
	public float64 Hp{ get; set; }
   /** 初始步数 */
	public int32 Stepnumber{ get; set; }
   /** 步数恢复时间 */
	public int32 Recover{ get; set; }
   /** 最大存储步数 */
	public int32 Stepmax{ get; set; }
   /** 连击判断时间 */
	public int32 Connecttime{ get; set; }
   /** 连击额外得分 */
	public int32 Connectscore{ get; set; }
   /** 祝福类型 */
	public string BlessType{ get; set; }
   /** 普攻技能延迟使用时间 */
	public int32 Skilltime{ get; set; }
	public Cfg_Quanju_Quanju_Item(int32 Id,int32 Score,int32 Damage,float64 Hp,int32 Stepnumber,int32 Recover,int32 Stepmax,int32 Connecttime,int32 Connectscore,string BlessType,int32 Skilltime)
	{
	  t.Id = Id;
	  t.Score = Score;
	  t.Damage = Damage;
	  t.Hp = Hp;
	  t.Stepnumber = Stepnumber;
	  t.Recover = Recover;
	  t.Stepmax = Stepmax;
	  t.Connecttime = Connecttime;
	  t.Connectscore = Connectscore;
	  t.BlessType = BlessType;
	  t.Skilltime = Skilltime;
	}
	public Cfg_Quanju_Quanju_Item Clone()
	{
		return new Cfg_Quanju_Quanju_Item(){
			Id:t.Id,
			Score:t.Score,
			Damage:t.Damage,
			Hp:t.Hp,
			Stepnumber:t.Stepnumber,
			Recover:t.Recover,
			Stepmax:t.Stepmax,
			Connecttime:t.Connecttime,
			Connectscore:t.Connectscore,
			BlessType:t.BlessType,
			Skilltime:t.Skilltime,
		}
	}
}


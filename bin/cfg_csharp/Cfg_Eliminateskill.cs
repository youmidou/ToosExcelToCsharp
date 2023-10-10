package cfg
/**
由 Cfg_Eliminateskill.xlsx excel文件生成 ...
author:yh 
*/
using System.Collections.Generic;
namespace Hotfix.ExcelConfig
{
/**
由 Cfg_Eliminateskill.xlsx excel文件生成 ...
author:yh 
*/
public class Cfg_Eliminateskill{
	public static Dictionary<string,Cfg_Eliminateskill_Eliminateskill_Item> Eliminateskill = new Dictionary<string,Cfg_Eliminateskill_Eliminateskill_Item>()
	{
		["1"] = new Cfg_Eliminateskill_Eliminateskill_Item("1","101","201","1","5,7","8","UI_skill_icon_101","UI_bottom_frame_101","500","2","4500"),
		["2"] = new Cfg_Eliminateskill_Eliminateskill_Item("2","105","202","3","1,10","14","UI_skill_icon_105","UI_bottom_frame_102","504","2","2000"),
		["3"] = new Cfg_Eliminateskill_Eliminateskill_Item("3","106","203","3","1,10","15","UI_skill_icon_106","UI_bottom_frame_103","505","2","2000"),
		["4"] = new Cfg_Eliminateskill_Eliminateskill_Item("4","107","204","4","2,15","16","UI_skill_icon_107","UI_bottom_frame_104","506","2","2000"),
		["5"] = new Cfg_Eliminateskill_Eliminateskill_Item("5","108","205","5","3,15","17","UI_skill_icon_108","UI_bottom_frame_105","507","2","2000"),
	};

}
public class Cfg_Eliminateskill_Eliminateskill_Item
{
   /** 主键 */
	public int32 Id{ get; set; }
   /** 文本id */
	public int32 Nameid{ get; set; }
   /** 描述id */
	public int32 Descriptionid{ get; set; }
   /** 技能类型 */
	public int32 Skilltype{ get; set; }
   /** 使用条件 */
	public string Deplete{ get; set; }
   /** 消除效果id */
	public int32 Eliminateid{ get; set; }
   /** 图标 */
	public string Skillicon{ get; set; }
   /** 底框 */
	public string Bottomframe{ get; set; }
   /** 可用时特效 */
	public int32 Effectskillok{ get; set; }
   /** 技能id */
	public int32 Heroskill{ get; set; }
   /** 英雄使用技能延迟时间 */
	public int32 Delaytime{ get; set; }
	public Cfg_Eliminateskill_Eliminateskill_Item(int32 Id,int32 Nameid,int32 Descriptionid,int32 Skilltype,string Deplete,int32 Eliminateid,string Skillicon,string Bottomframe,int32 Effectskillok,int32 Heroskill,int32 Delaytime)
	{
	  t.Id = Id;
	  t.Nameid = Nameid;
	  t.Descriptionid = Descriptionid;
	  t.Skilltype = Skilltype;
	  t.Deplete = Deplete;
	  t.Eliminateid = Eliminateid;
	  t.Skillicon = Skillicon;
	  t.Bottomframe = Bottomframe;
	  t.Effectskillok = Effectskillok;
	  t.Heroskill = Heroskill;
	  t.Delaytime = Delaytime;
	}
	public Cfg_Eliminateskill_Eliminateskill_Item Clone()
	{
		return new Cfg_Eliminateskill_Eliminateskill_Item(){
			Id:t.Id,
			Nameid:t.Nameid,
			Descriptionid:t.Descriptionid,
			Skilltype:t.Skilltype,
			Deplete:t.Deplete,
			Eliminateid:t.Eliminateid,
			Skillicon:t.Skillicon,
			Bottomframe:t.Bottomframe,
			Effectskillok:t.Effectskillok,
			Heroskill:t.Heroskill,
			Delaytime:t.Delaytime,
		}
	}
}


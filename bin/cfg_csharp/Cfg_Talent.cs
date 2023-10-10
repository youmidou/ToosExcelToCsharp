package cfg
/**
由 Cfg_Talent.xlsx excel文件生成 ...
author:yh 
*/
using System.Collections.Generic;
namespace Hotfix.ExcelConfig
{
/**
由 Cfg_Talent.xlsx excel文件生成 ...
author:yh 
*/
public class Cfg_Talent{
	public static Dictionary<string,Cfg_Talent_Talent_Item> Talent = new Dictionary<string,Cfg_Talent_Talent_Item>()
	{
		["1"] = new Cfg_Talent_Talent_Item("1","101","5001","1","UI_talent_101","UI_frame_101","1","1"),
		["2"] = new Cfg_Talent_Talent_Item("2","102","5002","1","UI_talent_102","UI_frame_102","0","2"),
		["3"] = new Cfg_Talent_Talent_Item("3","103","5003","1","UI_talent_103","UI_frame_103","0","3"),
		["4"] = new Cfg_Talent_Talent_Item("4","104","5004","1","UI_talent_104","UI_frame_104","1","4"),
		["5"] = new Cfg_Talent_Talent_Item("5","105","5005","2","UI_talent_105","UI_frame_105","1","5"),
		["6"] = new Cfg_Talent_Talent_Item("6","106","5006","2","UI_talent_106","UI_frame_106","0","6"),
		["7"] = new Cfg_Talent_Talent_Item("7","107","5007","2","UI_talent_107","UI_frame_107","1","7"),
		["8"] = new Cfg_Talent_Talent_Item("8","108","5008","2","UI_talent_108","UI_frame_108","0","8"),
	};

	public static Dictionary<string,Cfg_Talent_Talentcontent_Item> Talentcontent = new Dictionary<string,Cfg_Talent_Talentcontent_Item>()
	{
		["1"] = new Cfg_Talent_Talentcontent_Item("1","1001","1","1","",""),
		["2"] = new Cfg_Talent_Talentcontent_Item("2","1002","2","1","",""),
		["3"] = new Cfg_Talent_Talentcontent_Item("3","1003","2","2","",""),
		["4"] = new Cfg_Talent_Talentcontent_Item("4","1004","4","2","",""),
		["5"] = new Cfg_Talent_Talentcontent_Item("5","1005","5","2","",""),
	};

}
public class Cfg_Talent_Talent_Item
{
   /** ID:1~999999 */
	public int32 Id{ get; set; }
   /** 文本id */
	public int32 Nameid{ get; set; }
   /** 描述id */
	public int32 Descriptionid{ get; set; }
   /** 类型 */
	public int32 Talenttype{ get; set; }
   /** 图标 */
	public string Talenticon{ get; set; }
   /** 边框 */
	public string Frame{ get; set; }
   /** 是否可重复 */
	public int32 Repeat{ get; set; }
   /** 天赋效果 */
	public int32 Talentcontent{ get; set; }
	public Cfg_Talent_Talent_Item(int32 Id,int32 Nameid,int32 Descriptionid,int32 Talenttype,string Talenticon,string Frame,int32 Repeat,int32 Talentcontent)
	{
	  t.Id = Id;
	  t.Nameid = Nameid;
	  t.Descriptionid = Descriptionid;
	  t.Talenttype = Talenttype;
	  t.Talenticon = Talenticon;
	  t.Frame = Frame;
	  t.Repeat = Repeat;
	  t.Talentcontent = Talentcontent;
	}
	public Cfg_Talent_Talent_Item Clone()
	{
		return new Cfg_Talent_Talent_Item(){
			Id:t.Id,
			Nameid:t.Nameid,
			Descriptionid:t.Descriptionid,
			Talenttype:t.Talenttype,
			Talenticon:t.Talenticon,
			Frame:t.Frame,
			Repeat:t.Repeat,
			Talentcontent:t.Talentcontent,
		}
	}
}

public class Cfg_Talent_Talentcontent_Item
{
   /** 主键 */
	public int32 Id{ get; set; }
   /** 类型id */
	public int32 TalentType{ get; set; }
   /** 触发方式 */
	public int32 Trigger{ get; set; }
   /** 天赋目标 */
	public int32 Target{ get; set; }
   /** 属性改变 */
	public int32 PropertyChange{ get; set; }
   /** 增加buff */
	public int32 Buff{ get; set; }
	public Cfg_Talent_Talentcontent_Item(int32 Id,int32 TalentType,int32 Trigger,int32 Target,int32 PropertyChange,int32 Buff)
	{
	  t.Id = Id;
	  t.TalentType = TalentType;
	  t.Trigger = Trigger;
	  t.Target = Target;
	  t.PropertyChange = PropertyChange;
	  t.Buff = Buff;
	}
	public Cfg_Talent_Talentcontent_Item Clone()
	{
		return new Cfg_Talent_Talentcontent_Item(){
			Id:t.Id,
			TalentType:t.TalentType,
			Trigger:t.Trigger,
			Target:t.Target,
			PropertyChange:t.PropertyChange,
			Buff:t.Buff,
		}
	}
}


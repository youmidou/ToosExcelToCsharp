package cfg
/**
由 Cfg_Teshuchess.xlsx excel文件生成 ...
author:yh 
*/
using System.Collections.Generic;
namespace Hotfix.ExcelConfig
{
/**
由 Cfg_Teshuchess.xlsx excel文件生成 ...
author:yh 
*/
public class Cfg_Teshuchess{
	public static Dictionary<string,Cfg_Teshuchess_Teshuchess_Item> Teshuchess = new Dictionary<string,Cfg_Teshuchess_Teshuchess_Item>()
	{
		["1"] = new Cfg_Teshuchess_Teshuchess_Item("1","1","1001","1","1","1","1","2","","","1"),
		["2"] = new Cfg_Teshuchess_Teshuchess_Item("2","2","1002","2","1","2","","","","5","2"),
	};

}
public class Cfg_Teshuchess_Teshuchess_Item
{
   /** 主键 */
	public int32 Id{ get; set; }
   /** 规则id */
	public int32 Ruleid{ get; set; }
   /** 类型id */
	public int32 Ruletype{ get; set; }
   /** 是否可移动 */
	public int32 Ismove{ get; set; }
   /** 是否可选中 */
	public int32 Choose{ get; set; }
   /** 是否可消除 */
	public int32 Remove{ get; set; }
   /** 第1次相邻消除 */
	public int32 Remove1{ get; set; }
   /** 第2次相邻消除 */
	public int32 Remove2{ get; set; }
   /** 大于2次相邻消除 */
	public int32 Remove3{ get; set; }
   /** 存在时间 */
	public int32 Time{ get; set; }
   /** 重复生成 */
	public int32 Repeatable{ get; set; }
	public Cfg_Teshuchess_Teshuchess_Item(int32 Id,int32 Ruleid,int32 Ruletype,int32 Ismove,int32 Choose,int32 Remove,int32 Remove1,int32 Remove2,int32 Remove3,int32 Time,int32 Repeatable)
	{
	  t.Id = Id;
	  t.Ruleid = Ruleid;
	  t.Ruletype = Ruletype;
	  t.Ismove = Ismove;
	  t.Choose = Choose;
	  t.Remove = Remove;
	  t.Remove1 = Remove1;
	  t.Remove2 = Remove2;
	  t.Remove3 = Remove3;
	  t.Time = Time;
	  t.Repeatable = Repeatable;
	}
	public Cfg_Teshuchess_Teshuchess_Item Clone()
	{
		return new Cfg_Teshuchess_Teshuchess_Item(){
			Id:t.Id,
			Ruleid:t.Ruleid,
			Ruletype:t.Ruletype,
			Ismove:t.Ismove,
			Choose:t.Choose,
			Remove:t.Remove,
			Remove1:t.Remove1,
			Remove2:t.Remove2,
			Remove3:t.Remove3,
			Time:t.Time,
			Repeatable:t.Repeatable,
		}
	}
}


package cfg
/**
由 Cfg_AiPlayer.xlsx excel文件生成 ...
author:yh 
*/
using System.Collections.Generic;
namespace Hotfix.ExcelConfig
{
/**
由 Cfg_AiPlayer.xlsx excel文件生成 ...
author:yh 
*/
public class Cfg_AiPlayer{
	public static Dictionary<string,Cfg_AiPlayer_Aiplayer_Item> Aiplayer = new Dictionary<string,Cfg_AiPlayer_Aiplayer_Item>()
	{
		["1"] = new Cfg_AiPlayer_Aiplayer_Item("1","哈哈哈哈","1001.png","1001","1","0","1"),
		["2"] = new Cfg_AiPlayer_Aiplayer_Item("2","真不错啊","1001.png","1002","1","0","1"),
		["3"] = new Cfg_AiPlayer_Aiplayer_Item("3","天下第一","1001.png","1003","1","0","1"),
		["4"] = new Cfg_AiPlayer_Aiplayer_Item("4","三消大神","1001.png","1004","1","0","1"),
		["5"] = new Cfg_AiPlayer_Aiplayer_Item("5","开心消除","1001.png","1005","1","0","1"),
		[""] = new Cfg_AiPlayer_Aiplayer_Item("","","","","","",""),
	};

}
public class Cfg_AiPlayer_Aiplayer_Item
{
   /** 主键 */
	public int32 Id{ get; set; }
   /** 玩家姓名 */
	public string Name{ get; set; }
   /** 玩家头像 */
	public string Icon{ get; set; }
   /** 初始英雄ID */
	public int32 Roleid{ get; set; }
   /** 挑战模式 */
	public int32 Aimode{ get; set; }
   /** 奖杯数 */
	public int32 Cupnum{ get; set; }
   /** 行为树AI */
	public int32 Ai{ get; set; }
	public Cfg_AiPlayer_Aiplayer_Item(int32 Id,string Name,string Icon,int32 Roleid,int32 Aimode,int32 Cupnum,int32 Ai)
	{
	  t.Id = Id;
	  t.Name = Name;
	  t.Icon = Icon;
	  t.Roleid = Roleid;
	  t.Aimode = Aimode;
	  t.Cupnum = Cupnum;
	  t.Ai = Ai;
	}
	public Cfg_AiPlayer_Aiplayer_Item Clone()
	{
		return new Cfg_AiPlayer_Aiplayer_Item(){
			Id:t.Id,
			Name:t.Name,
			Icon:t.Icon,
			Roleid:t.Roleid,
			Aimode:t.Aimode,
			Cupnum:t.Cupnum,
			Ai:t.Ai,
		}
	}
}


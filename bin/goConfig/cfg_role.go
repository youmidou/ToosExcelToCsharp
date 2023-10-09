using System.Collections.Generic;
namespace Hotfix.ExcelConfig
{
/**
由 cfg_role.xlsx excel文件生成 ...
author:yh 
*/
public class cfg_role{
	public static Dictionary<string,cfg_role_role2_Item> role2 = new Dictionary<string,cfg_role_role2_Item>()
	{
		["1"] = new cfg_role_role2_Item(1,1,1,1,"火龙1","UI_Card_Head_21120",1,10000,10001,10001,"1,100;2,5;3,10","0,10","15,15",0,"0,5185,0","2;1","","","","","",""),
		["2"] = new cfg_role_role2_Item(2,1,1,1,"火龙2","UI_Card_Head_21120",2,10000,10001,10001,"1,100;2,5;3,10","0,10","30,15",1,"0,7600,0","2;1","","","","","",""),
		[""] = new cfg_role_role2_Item(0,0,0,0,"","",0,0,0,0," ","","",0,"","","","","","","",""),
	};
}
public class cfg_role_role2_Item
{
   /** 唯一ID */
	public int id{ get; set; }
   /** 角色资源（预制件ID） */
	public int prefab{ get; set; }
   /** 展示模型 */
	public int show{ get; set; }
   /** 角色初始等级 */
	public int level{ get; set; }
   /** 名称 */
	public string name{ get; set; }
   /** 头像 */
	public string head{ get; set; }
   /** 角色品质 */
	public int quality{ get; set; }
   /** 模型比列 */
	public int modelsize{ get; set; }
   /** 升级特效 */
	public int levelupeffect{ get; set; }
   /** 死亡特效 */
	public int dieeffect{ get; set; }
   /** 角色属性 */
	public string property{ get; set; }
   /** 我方血条偏移(x,y) */
	public string bloodline{ get; set; }
   /** 血条长度 */
	public string bloodlength{ get; set; }
   /** 角色类型 */
	public int toletype{ get; set; }
   /** 角色伤害检测范围 */
	public string detect{ get; set; }
   /** 主动技能 */
	public string skill{ get; set; }
   /** 模型尺寸(缩放) */
	public string scale{ get; set; }
   /** 攻击表情 */
	public string atkexpress{ get; set; }
   /** 受击表情 */
	public string hitexpress{ get; set; }
   /** 血条闪烁血量值 */
	public string flickehp{ get; set; }
   /** 购买角色花费金币数 */
	public string buy{ get; set; }
   /** 角色激活奖杯数量 */
	public string activation{ get; set; }
	public cfg_role_role2_Item(int id,int prefab,int show,int level,string name,string head,int quality,int modelsize,int levelupeffect,int dieeffect,string property,string bloodline,string bloodlength,int toletype,string detect,string skill,string scale,string atkexpress,string hitexpress,string flickehp,string buy,string activation)
	{
	  this.id = id;
	  this.prefab = prefab;
	  this.show = show;
	  this.level = level;
	  this.name = name;
	  this.head = head;
	  this.quality = quality;
	  this.modelsize = modelsize;
	  this.levelupeffect = levelupeffect;
	  this.dieeffect = dieeffect;
	  this.property = property;
	  this.bloodline = bloodline;
	  this.bloodlength = bloodlength;
	  this.toletype = toletype;
	  this.detect = detect;
	  this.skill = skill;
	  this.scale = scale;
	  this.atkexpress = atkexpress;
	  this.hitexpress = hitexpress;
	  this.flickehp = flickehp;
	  this.buy = buy;
	  this.activation = activation;
	}
}

}

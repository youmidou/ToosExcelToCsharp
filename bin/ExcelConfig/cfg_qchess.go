package ExcelConfig
/**
由 cfg_qchess.xlsx excel文件生成 ...
author:yh 
*/
type cfg_qchess struct{
	qchess map[string]*cfg_qchess_qchess_Item
}
type cfg_qchess_qchess_Item struct {
   /** 棋子ID */
	id int32 
   /** 棋子名称 */
	name string 
   /** 棋子类型 */
	type int32 
   /** 棋子颜色 */
	color int32 
   /** 棋子自身效果（1伤害，2回血） */
	effect int32 
   /** 棋子预制体ID */
	prefabid int32 
   /** 棋子模型碰撞体积
格式：x,y,z
万分比 */
	cheese_scale string 
   /** 合成方式
 */
	depotid int32 
   /** 单个特殊棋子爆炸的效果ID */
	trigger_type int32 
   /** 棋子使用优先级
（AI） */
	use_priority int32 
   /** 棋子合成优先级
（AI） */
	born_priority int32 
   /** 特殊棋子合成特效（棋子本身） */
	composite_effect int32 
   /** 棋子提示特效（棋子本身） */
	prompt_effect int32 
   /** 棋子选中特效（棋子位置） */
	chose_effect int32 
   /** 棋子翻转特效（棋子位置） */
	flip_effect int32 
   /** 通用合成中心高光特效（棋子本身 */
	cheescomposite_effect int32 
   /** 通用合成棋盘格子表层高光特效（棋子位置） */
	cheesbordgrow_effect int32 
   /** 激活特效排队（棋子本身） */
	activewait_effect int32 
   /** 通用参与合成的棋子的拖尾特效（棋子本身） */
	cheesactivewait_effect int32 
   /** 棋子拖尾特效（棋子本身） */
	trail_effect int32 
   /** 激活特效（棋子本身） */
	cheesactive_effect int32 
}
func (t *cfg_qchess_qchess_Item) Init(id int32,name string,type int32,color int32,effect int32,prefabid int32,cheese_scale string,depotid int32,trigger_type int32,use_priority int32,born_priority int32,composite_effect int32,prompt_effect int32,chose_effect int32,flip_effect int32,cheescomposite_effect int32,cheesbordgrow_effect int32,activewait_effect int32,cheesactivewait_effect int32,trail_effect int32,cheesactive_effect int32) {
	  t.id = id
	  t.name = name
	  t.type = type
	  t.color = color
	  t.effect = effect
	  t.prefabid = prefabid
	  t.cheese_scale = cheese_scale
	  t.depotid = depotid
	  t.trigger_type = trigger_type
	  t.use_priority = use_priority
	  t.born_priority = born_priority
	  t.composite_effect = composite_effect
	  t.prompt_effect = prompt_effect
	  t.chose_effect = chose_effect
	  t.flip_effect = flip_effect
	  t.cheescomposite_effect = cheescomposite_effect
	  t.cheesbordgrow_effect = cheesbordgrow_effect
	  t.activewait_effect = activewait_effect
	  t.cheesactivewait_effect = cheesactivewait_effect
	  t.trail_effect = trail_effect
	  t.cheesactive_effect = cheesactive_effect
	}


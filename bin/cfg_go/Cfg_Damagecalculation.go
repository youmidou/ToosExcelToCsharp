package cfg_go
/**
由 Cfg_Damagecalculation.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Damagecalculation struct{
	Damage map[int32]*Cfg_Damagecalculation_Damage_Item
}
type Cfg_Damagecalculation_Damage_Item struct {
   /** 主键id */
	Id int32 `json:"Id"`
   /** 消除类型（注释：1大招，2祝福，3其他,4特殊棋子
） */
	EliminaTionType int32 `json:"EliminaTionType"`
   /** 棋子颜色 */
	Color int32 `json:"Color"`
   /** 结算类型（注释：1、回血，2、伤害
） */
	DamageType int32 `json:"DamageType"`
   /** 修正系数 */
	CorrectNum float64 `json:"CorrectNum"`
}
func (t *Cfg_Damagecalculation_Damage_Item) Init(Id int32,EliminaTionType int32,Color int32,DamageType int32,CorrectNum float64) {
	  t.Id = Id
	  t.EliminaTionType = EliminaTionType
	  t.Color = Color
	  t.DamageType = DamageType
	  t.CorrectNum = CorrectNum
	}
func (t *Cfg_Damagecalculation_Damage_Item) Clone() *Cfg_Damagecalculation_Damage_Item {
	return &Cfg_Damagecalculation_Damage_Item{
		Id:t.Id,
		EliminaTionType:t.EliminaTionType,
		Color:t.Color,
		DamageType:t.DamageType,
		CorrectNum:t.CorrectNum,
	}
}


package cfg_go
/**
由 Cfg_Goods.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Goods struct{
	Good map[int32]*Cfg_Goods_Good_Item
}
type Cfg_Goods_Good_Item struct {
   /** 主键 */
	Id int32 `json:"Id"`
   /** 物品类型
(1、道具,2、英雄卡牌,3、礼包) */
	GoodType int32 `json:"GoodType"`
   /** 物品名称 */
	Name string `json:"Name"`
   /** 物品描述 */
	Des string `json:"Des"`
   /** 品质
(1、蓝色,2、紫色,3、橙色) */
	Quality int32 `json:"Quality"`
   /** 礼包物品 */
	GiftBag string `json:"GiftBag"`
   /** 英雄ID */
	RoleId string `json:"RoleId"`
}
func (t *Cfg_Goods_Good_Item) Init(Id int32,GoodType int32,Name string,Des string,Quality int32,GiftBag string,RoleId string) {
	  t.Id = Id
	  t.GoodType = GoodType
	  t.Name = Name
	  t.Des = Des
	  t.Quality = Quality
	  t.GiftBag = GiftBag
	  t.RoleId = RoleId
	}
func (t *Cfg_Goods_Good_Item) Clone() *Cfg_Goods_Good_Item {
	return &Cfg_Goods_Good_Item{
		Id:t.Id,
		GoodType:t.GoodType,
		Name:t.Name,
		Des:t.Des,
		Quality:t.Quality,
		GiftBag:t.GiftBag,
		RoleId:t.RoleId,
	}
}


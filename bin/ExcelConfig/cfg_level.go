package ExcelConfig
/**
由 cfg_level.xlsx excel文件生成 ...
author:yh 
*/
type cfg_level struct{
	level map[string]*cfg_level_level_Item
}
type cfg_level_level_Item struct {
   /** ID:1~999999 */
	id int32 
   /** 战斗模式 */
	type int32 
   /** 奖杯数量 */
	cup int32 
   /** 场景切片效果 */
	pagesplit int32 
   /** 播放出场镜头 */
	performance int32 
   /** 摄像机控制 */
	controlcamera int32 
   /** 战斗时长 */
	fighttime int32 
   /** 加时赛时长 */
	overtime int32 
   /** 战场总格子大小 X宽度，y长度 */
	battlefield_size string 
   /** 英雄生成坐标点 */
	rolebuild string 
   /** 棋盘配置 */
	chess string 
   /** 重置棋盘 */
	chessreset string 
   /** 棋盘高 */
	chesshight int32 
   /** 棋盘宽 */
	chesswidth int32 
   /** 棋盘资源 */
	chessres string 
   /** 背景音乐 */
	music string 
}
func (t *cfg_level_level_Item) Init(id int32,type int32,cup int32,pagesplit int32,performance int32,controlcamera int32,fighttime int32,overtime int32,battlefield_size string,rolebuild string,chess string,chessreset string,chesshight int32,chesswidth int32,chessres string,music string) {
	  t.id = id
	  t.type = type
	  t.cup = cup
	  t.pagesplit = pagesplit
	  t.performance = performance
	  t.controlcamera = controlcamera
	  t.fighttime = fighttime
	  t.overtime = overtime
	  t.battlefield_size = battlefield_size
	  t.rolebuild = rolebuild
	  t.chess = chess
	  t.chessreset = chessreset
	  t.chesshight = chesshight
	  t.chesswidth = chesswidth
	  t.chessres = chessres
	  t.music = music
	}


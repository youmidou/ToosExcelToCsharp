package ExcelConfig
/**
由 cfg_level.xlsx excel文件生成 ...
author:yh 
*/
type cfg_level struct{
Level map[string]*cfg_level_Level_Item
}
type cfg_level_Level_Item struct {
   /** ID:1~999999 */
	Id int32 
   /** 战斗模式 */
	Type int32 
   /** 奖杯数量 */
	Cup int32 
   /** 场景切片效果 */
	Pagesplit int32 
   /** 播放出场镜头 */
	Performance int32 
   /** 摄像机控制 */
	Controlcamera int32 
   /** 战斗时长 */
	Fighttime int32 
   /** 加时赛时长 */
	Overtime int32 
   /** 战场总格子大小 X宽度，y长度 */
	BattlefieldSize string 
   /** 英雄生成坐标点 */
	Rolebuild string 
   /** 棋盘配置 */
	Chess string 
   /** 重置棋盘 */
	Chessreset string 
   /** 棋盘高 */
	Chesshight int32 
   /** 棋盘宽 */
	Chesswidth int32 
   /** 棋盘资源 */
	Chessres string 
   /** 背景音乐 */
	Music string 
}
func (t *cfg_level_Level_Item) Init(Id int32,Type int32,Cup int32,Pagesplit int32,Performance int32,Controlcamera int32,Fighttime int32,Overtime int32,BattlefieldSize string,Rolebuild string,Chess string,Chessreset string,Chesshight int32,Chesswidth int32,Chessres string,Music string) {
	  t.Id = Id
	  t.Type = Type
	  t.Cup = Cup
	  t.Pagesplit = Pagesplit
	  t.Performance = Performance
	  t.Controlcamera = Controlcamera
	  t.Fighttime = Fighttime
	  t.Overtime = Overtime
	  t.BattlefieldSize = BattlefieldSize
	  t.Rolebuild = Rolebuild
	  t.Chess = Chess
	  t.Chessreset = Chessreset
	  t.Chesshight = Chesshight
	  t.Chesswidth = Chesswidth
	  t.Chessres = Chessres
	  t.Music = Music
	}


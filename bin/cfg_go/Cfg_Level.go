package cfg_go
/**
由 Cfg_Level.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Level struct{
	Level map[string]*Cfg_Level_Level_Item
}
type Cfg_Level_Level_Item struct {
   /** ID:1~999999 */
	Id int32 `json:"Id"`
   /** 战斗模式 */
	Type int32 `json:"Type"`
   /** 奖杯数量 */
	Cup int32 `json:"Cup"`
   /** 场景切片效果 */
	Pagesplit int32 `json:"Pagesplit"`
   /** 播放出场镜头 */
	Performance int32 `json:"Performance"`
   /** 摄像机控制 */
	Controlcamera int32 `json:"Controlcamera"`
   /** 战斗时长 */
	Fighttime int32 `json:"Fighttime"`
   /** 加时赛时长 */
	Overtime int32 `json:"Overtime"`
   /** 战场总格子大小 X宽度，y长度 */
	BattlefieldSize string `json:"BattlefieldSize"`
   /** 英雄生成坐标点 */
	Rolebuild string `json:"Rolebuild"`
   /** 英雄出场特效 */
	BuildEffect string `json:"BuildEffect"`
   /** 棋盘配置 */
	Chess string `json:"Chess"`
   /** 重置棋盘 */
	Chessreset string `json:"Chessreset"`
   /** 棋盘高 */
	Chesshight int32 `json:"Chesshight"`
   /** 棋盘宽 */
	Chesswidth int32 `json:"Chesswidth"`
   /** 棋盘资源 */
	Chessres string `json:"Chessres"`
   /** 背景音乐 */
	Music string `json:"Music"`
}
func (t *Cfg_Level_Level_Item) Init(Id int32,Type int32,Cup int32,Pagesplit int32,Performance int32,Controlcamera int32,Fighttime int32,Overtime int32,BattlefieldSize string,Rolebuild string,BuildEffect string,Chess string,Chessreset string,Chesshight int32,Chesswidth int32,Chessres string,Music string) {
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
	  t.BuildEffect = BuildEffect
	  t.Chess = Chess
	  t.Chessreset = Chessreset
	  t.Chesshight = Chesshight
	  t.Chesswidth = Chesswidth
	  t.Chessres = Chessres
	  t.Music = Music
	}
func (t *Cfg_Level_Level_Item) Clone() *Cfg_Level_Level_Item {
	return &Cfg_Level_Level_Item{
		Id:t.Id,
		Type:t.Type,
		Cup:t.Cup,
		Pagesplit:t.Pagesplit,
		Performance:t.Performance,
		Controlcamera:t.Controlcamera,
		Fighttime:t.Fighttime,
		Overtime:t.Overtime,
		BattlefieldSize:t.BattlefieldSize,
		Rolebuild:t.Rolebuild,
		BuildEffect:t.BuildEffect,
		Chess:t.Chess,
		Chessreset:t.Chessreset,
		Chesshight:t.Chesshight,
		Chesswidth:t.Chesswidth,
		Chessres:t.Chessres,
		Music:t.Music,
	}
}


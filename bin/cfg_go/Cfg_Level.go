package cfg_go
/**
由 Cfg_Level.xlsx excel文件生成 ...
author:yh 
*/
type Cfg_Level struct{
	Level map[int32]*Cfg_Level_Level_Item
}
type Cfg_Level_Level_Item struct {
   /** ID:1~999999 */
	Id int32 `json:"Id"`
   /** 战斗模式
(1、1v1模式，2、4V4模式) */
	Type int32 `json:"Type"`
   /** 奖杯数量 */
	Cup int32 `json:"Cup"`
   /** 场景切片效果 */
	Pagesplit int32 `json:"Pagesplit"`
   /** 播放出场镜头 */
	Performance int32 `json:"Performance"`
   /** 摄像机控制 */
	ControlCamera int32 `json:"ControlCamera"`
   /** 战斗时长 */
	FightTime int32 `json:"FightTime"`
   /** 加时赛时长 */
	OverTime int32 `json:"OverTime"`
   /** 战场总格子大小 X宽度，y长度 */
	BattleFieldSize string `json:"BattleFieldSize"`
   /** 英雄生成坐标点 */
	RoleBuild string `json:"RoleBuild"`
   /** 英雄出场特效 */
	BuildEffect string `json:"BuildEffect"`
   /** 棋盘配置 */
	Chess string `json:"Chess"`
   /** 重置棋盘 */
	ChessReset string `json:"ChessReset"`
   /** 棋盘高 */
	ChessHight int32 `json:"ChessHight"`
   /** 棋盘宽 */
	ChessWidth int32 `json:"ChessWidth"`
   /** 棋盘资源 */
	Chessres string `json:"Chessres"`
   /** 背景音乐 */
	Music string `json:"Music"`
}
func (t *Cfg_Level_Level_Item) Init(Id int32,Type int32,Cup int32,Pagesplit int32,Performance int32,ControlCamera int32,FightTime int32,OverTime int32,BattleFieldSize string,RoleBuild string,BuildEffect string,Chess string,ChessReset string,ChessHight int32,ChessWidth int32,Chessres string,Music string) {
	  t.Id = Id
	  t.Type = Type
	  t.Cup = Cup
	  t.Pagesplit = Pagesplit
	  t.Performance = Performance
	  t.ControlCamera = ControlCamera
	  t.FightTime = FightTime
	  t.OverTime = OverTime
	  t.BattleFieldSize = BattleFieldSize
	  t.RoleBuild = RoleBuild
	  t.BuildEffect = BuildEffect
	  t.Chess = Chess
	  t.ChessReset = ChessReset
	  t.ChessHight = ChessHight
	  t.ChessWidth = ChessWidth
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
		ControlCamera:t.ControlCamera,
		FightTime:t.FightTime,
		OverTime:t.OverTime,
		BattleFieldSize:t.BattleFieldSize,
		RoleBuild:t.RoleBuild,
		BuildEffect:t.BuildEffect,
		Chess:t.Chess,
		ChessReset:t.ChessReset,
		ChessHight:t.ChessHight,
		ChessWidth:t.ChessWidth,
		Chessres:t.Chessres,
		Music:t.Music,
	}
}


package main

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	screenWidth  = 640
	screenHeight = 480
	maxPlayerHP  = 5 // 自機の最大耐久度
)

var (
	playerImg *ebiten.Image
	enemyImg  *ebiten.Image
	bossImg   *ebiten.Image
)

type Bullet struct {
	x, y    float64
	isEnemy bool
}

type Enemy struct {
	x, y  float64
	speed float64
}

type Boss struct {
	x, y      float64
	hp        int
	maxHP     int
	dir       float64
	shootCool int
	active    bool
}

// Particle パーティクル（火花）の構造体
type Particle struct {
	x, y          float64
	vx, vy        float64 // 移動速度（ベクトル）
	color         color.RGBA
	life          int // 残り生存時間（フレーム数）
	maxLife       int
}

type Game struct {
	playerX    float64
	playerY    float64
	playerHP   int // 自機の現在のHP
	mutekiTimer int // ダメージ後の無敵時間カウント
	bullets    []Bullet
	enemies    []Enemy
	boss       Boss
	particles  []Particle // 画面上の全パーティクルを管理
	score      int
	spawnTimer int
	gameOver   bool
	gameClear  bool
}

func createGameImages() {
	// 1. 自機 (16x16, 緑)
	pRaw := image.NewRGBA(image.Rect(0, 0, 16, 16))
	pColor := color.RGBA{0, 255, 128, 255}
	for y := 0; y < 16; y++ {
		for x := 8 - (y / 2); x <= 8+(y/2); x++ {
			pRaw.Set(x, y, pColor)
		}
	}
	playerImg = ebiten.NewImageFromImage(pRaw)

	// 2. 雑魚敵 (16x16, 赤)
	eRaw := image.NewRGBA(image.Rect(0, 0, 16, 16))
	eColor := color.RGBA{255, 100, 100, 255}
	for y := 2; y < 14; y++ {
		for x := 2; x < 14; x++ {
			if (x+y)%3 != 0 {
				eRaw.Set(x, y, eColor)
			}
		}
	}
	enemyImg = ebiten.NewImageFromImage(eRaw)

	// 3. ボス (64x32, 紫)
	bRaw := image.NewRGBA(image.Rect(0, 0, 64, 32))
	bColor := color.RGBA{180, 50, 255, 255}
	for y := 0; y < 32; y++ {
		for x := y; x < 64-y; x++ {
			bRaw.Set(x, y, bColor)
		}
	}
	bossImg = ebiten.NewImageFromImage(bRaw)
}

func NewGame() *Game {
	rand.Seed(time.Now().UnixNano())
	createGameImages()

	return &Game{
		playerX:     screenWidth/2 - 8,
		playerY:     screenHeight - 50,
		playerHP:    maxPlayerHP, // HPを5に設定
		mutekiTimer: 0,
		bullets:     []Bullet{},
		enemies:     []Enemy{},
		boss: Boss{
			x:      screenWidth/2 - 32,
			y:      -50,
			hp:     30,
			maxHP:  30,
			dir:    1,
			active: false,
		},
		particles:  []Particle{},
		score:      0,
		spawnTimer: 0,
		gameOver:   false,
		gameClear:  false,
	}
}

// パーティクルを発生させる補助関数
func (g *Game) spawnExplosion(x, y float64, pColor color.RGBA, count int) {
	for i := 0; i < count; i++ {
		// 四方に散らばるランダムな速度を計算
		speed := 1.0 + rand.Float64()*3.0
		vx := speed * (rand.Float64() - 0.5) * 2
		vy := speed * (rand.Float64() - 0.5) * 2
		life := 15 + rand.Intn(15) // 15〜30フレーム生存

		g.particles = append(g.particles, Particle{
			x:       x,
			y:       y,
			vx:      vx,
			vy:      vy,
			color:   pColor,
			life:    life,
			maxLife: life,
		})
	}
}

func (g *Game) Update() error {
	if g.gameOver || g.gameClear {
		if ebiten.IsKeyPressed(ebiten.KeyR) {
			*g = *NewGame()
		}
		return nil
	}

	// 無敵時間のカウント減少
	if g.mutekiTimer > 0 {
		g.mutekiTimer--
	}

	// 1. 自機の移動
	if ebiten.IsKeyPressed(ebiten.KeyLeft) || ebiten.IsKeyPressed(ebiten.KeyA) {
		g.playerX -= 4
		if g.playerX < 0 {
			g.playerX = 0
		}
	}
	if ebiten.IsKeyPressed(ebiten.KeyRight) || ebiten.IsKeyPressed(ebiten.KeyD) {
		g.playerX += 4
		if g.playerX > screenWidth-16 {
			g.playerX = screenWidth - 16
		}
	}

	// 2. 自機の弾発射
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.bullets = append(g.bullets, Bullet{x: g.playerX + 6, y: g.playerY, isEnemy: false})
	}

	// 3. ボス出現チェックと雑魚スポーン
	if g.score >= 1000 && !g.boss.active && g.boss.hp > 0 {
		g.boss.active = true
	}

	if !g.boss.active {
		g.spawnTimer++
		if g.spawnTimer >= 30 {
			g.spawnTimer = 0
			g.enemies = append(g.enemies, Enemy{
				x:     rand.Float64() * (screenWidth - 16),
				y:     -16,
				speed: 2 + rand.Float64()*3,
			})
		}
	}

	// 4. ボスの行動ロジック
	if g.boss.active {
		if g.boss.y < 50 {
			g.boss.y += 1
		} else {
			g.boss.x += g.boss.dir * 2
			if g.boss.x <= 0 || g.boss.x >= screenWidth-64 {
				g.boss.dir *= -1
			}

			g.boss.shootCool++
			if g.boss.shootCool >= 30 {
				g.boss.shootCool = 0
				g.bullets = append(g.bullets, Bullet{x: g.boss.x + 12, y: g.boss.y + 32, isEnemy: true})
				g.bullets = append(g.bullets, Bullet{x: g.boss.x + 32, y: g.boss.y + 32, isEnemy: true})
				g.bullets = append(g.bullets, Bullet{x: g.boss.x + 52, y: g.boss.y + 32, isEnemy: true})
			}
		}
	}

	// 5. パーティクルの更新
	var activeParticles []Particle
	for _, p := range g.particles {
		p.x += p.vx
		p.y += p.vy
		p.life--
		if p.life > 0 {
			activeParticles = append(activeParticles, p)
		}
	}
	g.particles = activeParticles

	// 6. 弾の移動処理とプレイヤーへの当たり判定
	var activeBullets []Bullet
	for _, b := range g.bullets {
		if b.isEnemy {
			b.y += 4
			// 敵の弾 vs プレイヤー（無敵時間中でない場合のみ）
			if g.mutekiTimer == 0 && b.x < g.playerX+16 && b.x+4 > g.playerX && b.y < g.playerY+16 && b.y+10 > g.playerY {
				g.playerHP--
				g.mutekiTimer = 60 // 1秒間の無敵時間
				g.spawnExplosion(g.playerX+8, g.playerY+8, color.RGBA{0, 255, 128, 255}, 15) // 自機被弾（緑のエフェクト）
				if g.playerHP <= 0 {
					g.gameOver = true
				}
				continue // 弾は消滅
			}
			if b.y < screenHeight {
				activeBullets = append(activeBullets, b)
			}
		} else {
			b.y -= 8
			if b.y > -10 {
				activeBullets = append(activeBullets, b)
			}
		}
	}
	g.bullets = activeBullets

	// 7. 雑魚敵の移動とプレイヤーとの衝突判定
	var activeEnemies []Enemy
	for _, e := range g.enemies {
		e.y += e.speed
		if g.mutekiTimer == 0 && e.x < g.playerX+16 && e.x+16 > g.playerX && e.y < g.playerY+16 && e.y+16 > g.playerY {
			g.playerHP--
			g.mutekiTimer = 60
			g.spawnExplosion(g.playerX+8, g.playerY+8, color.RGBA{0, 255, 128, 255}, 15)
			if g.playerHP <= 0 {
				g.gameOver = true
			}
			// ぶつかった雑魚敵は消滅させる（エフェクト付き）
			g.spawnExplosion(e.x+8, e.y+8, color.RGBA{255, 100, 100, 255}, 10)
			continue
		}
		if e.y < screenHeight {
			activeEnemies = append(activeEnemies, e)
		}
	}
	g.enemies = activeEnemies

	// 8. プレイヤーの弾 vs 雑魚敵
	var nextEnemies []Enemy
	for _, e := range g.enemies {
		hit := false
		var nextBullets []Bullet
		for _, b := range g.bullets {
			if !b.isEnemy && b.x < e.x+16 && b.x+4 > e.x && b.y < e.y+16 && b.y+10 > e.y {
				hit = true
				g.score += 100
				g.spawnExplosion(e.x+8, e.y+8, color.RGBA{255, 200, 0, 255}, 12) // 敵撃破（オレンジの火花）
				continue
			}
			nextBullets = append(nextBullets, b)
		}
		g.bullets = nextBullets
		if !hit {
			nextEnemies = append(nextEnemies, e)
		}
	}
	g.enemies = nextEnemies

	// 9. プレイヤーの弾 vs ボス
	if g.boss.active {
		var nextBullets []Bullet
		for _, b := range g.bullets {
			if !b.isEnemy && b.x < g.boss.x+64 && b.x+4 > g.boss.x && b.y < g.boss.y+32 && b.y+10 > g.boss.y {
				g.boss.hp--
				// ボスへの通常ヒットエフェクト（小さな紫の火花）
				g.spawnExplosion(b.x, b.y, color.RGBA{200, 100, 255, 255}, 3)
				
				if g.boss.hp <= 0 {
					g.boss.active = false
					g.score += 5000
					g.gameClear = true
					// ボス撃破時の大爆発パーティクル！
					g.spawnExplosion(g.boss.x+32, g.boss.y+16, color.RGBA{255, 50, 50, 255}, 100)
				}
				continue
			}
			nextBullets = append(nextBullets, b)
		}
		g.bullets = nextBullets
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{10, 10, 30, 255})

	// 弾の描画
	for _, b := range g.bullets {
		c := color.RGBA{255, 255, 0, 255}
		if b.isEnemy {
			c = color.RGBA{255, 0, 180, 255}
		}
		ebitenutil.DrawRect(screen, b.x, b.y, 4, 10, c)
	}

	// 自機の描画（無敵時間中は点滅させる演出）
	if g.mutekiTimer == 0 || (g.mutekiTimer/4)%2 == 0 {
		pOpts := &ebiten.DrawImageOptions{}
		pOpts.GeoM.Translate(g.playerX, g.playerY)
		screen.DrawImage(playerImg, pOpts)
	}

	// 雑魚敵の描画
	for _, e := range g.enemies {
		eOpts := &ebiten.DrawImageOptions{}
		eOpts.GeoM.Translate(e.x, e.y)
		screen.DrawImage(enemyImg, eOpts)
	}

	// ボスの描画
	if g.boss.active {
		bOpts := &ebiten.DrawImageOptions{}
		bOpts.GeoM.Translate(g.boss.x, g.boss.y)
		screen.DrawImage(bossImg, bOpts)

		barWidth := 64.0
		currentBarWidth := barWidth * (float64(g.boss.hp) / float64(g.boss.maxHP))
		ebitenutil.DrawRect(screen, g.boss.x, g.boss.y-10, barWidth, 4, color.RGBA{255, 0, 0, 255})
		ebitenutil.DrawRect(screen, g.boss.x, g.boss.y-10, currentBarWidth, 4, color.RGBA{0, 255, 0, 255})
	}

	// パーティクルの描画（徐々に小さく、透明にしていく）
	for _, p := range g.particles {
		lifeRatio := float64(p.life) / float64(p.maxLife)
		size := 1.0 + 3.0*lifeRatio // 生存時間に合わせてサイズを小さくする
		
		// アルファ値（透明度）を変化させる
		c := p.color
		c.A = uint8(255 * lifeRatio)

		ebitenutil.DrawRect(screen, p.x, p.y, size, size, c)
	}

	// UI表示（スコアと自機のシールド/HP）
	ebitenutil.DebugPrint(screen, fmt.Sprintf("SCORE: %d", g.score))
	
	// 自機のHPバー（シールド）を表示
	ebitenutil.DebugPrintAt(screen, "SHIELD:", 10, screenHeight-25)
	for i := 0; i < maxPlayerHP; i++ {
		c := color.RGBA{50, 50, 50, 255} // ダメージを受けた枠（グレー）
		if i < g.playerHP {
			c = color.RGBA{0, 255, 128, 255} // 残りHP（黄緑）
		}
		ebitenutil.DrawRect(screen, float64(70+i*15), screenHeight-22, 10, 10, c)
	}

	if g.score < 1000 {
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Boss approaches at 1000 pts! (%d/1000)", g.score), 10, screenHeight-45)
	} else if g.boss.active {
		ebitenutil.DebugPrintAt(screen, "BOSS BATTLE!", screenWidth/2-35, 15)
	}

	if g.gameOver {
		ebitenutil.DebugPrintAt(screen, "GAME OVER", screenWidth/2-30, screenHeight/2)
		ebitenutil.DebugPrintAt(screen, "Press 'R' to Restart", screenWidth/2-55, screenHeight/2+20)
	} else if g.gameClear {
		ebitenutil.DebugPrintAt(screen, "VICTORY! GAME CLEAR!", screenWidth/2-65, screenHeight/2)
		ebitenutil.DebugPrintAt(screen, "Press 'R' to Play Again", screenWidth/2-60, screenHeight/2+20)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Space Action Game - Particle Update")

	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(err)
	}
}
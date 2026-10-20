// tinygo build -o AnamorphicEqualizerBUBsort.uf2 -target=pico -size short ./main.go
// tinygo flash -target=pico -size short .
// 「ナイトライダーのあれ」を多連装フルカラーシリアル制御LEDで再現するために、
// バブルソート（Bubble Sort）を応用してみました。

package main

import (
//	"fmt"
	"image/color"
	"machine"
	"time"

	pio "github.com/tinygo-org/pio/rp2-pio"
	"github.com/tinygo-org/pio/rp2-pio/piolib"
)

type WS2812B struct {
	Pin machine.Pin
	ws  *piolib.WS2812B
}

func NewWS2812B(pin machine.Pin) *WS2812B {
	s, _ := pio.PIO0.ClaimStateMachine()
	ws, _ := piolib.NewWS2812B(s, pin)
	ws.EnableDMA(true)
	return &WS2812B{
		ws: ws,
	}
}

func (ws *WS2812B) PutColor(c color.Color) {
	ws.ws.PutColor(c)
}

func (ws *WS2812B) WriteRaw(rawGRB []uint32) error {
	return ws.ws.WriteRaw(rawGRB)
}

func main() {
	colors := []uint32{
		0x00800000, 0x00000000, 0x00000000,
		0x00000000, 0x00000000, 0x00000000,
		0x00000000, 0x00000000, 0x00000000,
		0x00000000, 0x00000000, 0x00000000,
    }

//	time.Sleep(time.Millisecond * 5000)
	// 多連装フルカラーRGB LEDデバイスの初期化
	ws := NewWS2812B(machine.GPIO1)
//	fmt.Printf("Anamorphic Equalizer by Bubble Sort\n")
	// 点灯時間の設定
	wait := time.Millisecond * 100
	// 配列のサイズを取得する。
	n := len(colors)
	// LED表示をクリアする。
	c := color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x00}
	for i := 0; i < n; i++ {
		ws.PutColor(c)
	}
	swapped := false	// ソート対象のデータが存在している間は、trueとなる。
	for {
		// 昇順バブルソート開始
		for i := 0; i < n-1; i++ {
			swapped = false
			for j := 0; j < n-i-1; j++ {
			//	fmt.Printf("%d,%d", i, j)
				if colors[j] > colors[j+1] {	// 大きなデータを後方に移動
					// 要素を入れ替える
					colors[j], colors[j+1] = colors[j+1], colors[j]
					swapped = true
			//		fmt.Printf(" %d,%d", colors[i], colors[j])
					ws.WriteRaw(colors)	// 要素を入れ替えが生じたら、現在の配列状態をLED群に転送
					time.Sleep(wait)
				}
			//	fmt.Printf("\n")
			}
			if !swapped {
    	        break	// ソート対象のデータが無くなったら、ここで処理を打ち切り。
        	}
		}
		// 降順バブルソート開始
  		for i := 0; i < n-1; i++ {
			swapped = false
			for j := 0; j < n-i-1; j++ {
			//	fmt.Printf("%d,%d", i, j)
				if colors[j] < colors[j+1] {	// 小さいデータを後方に移動
					// 要素を入れ替える
					colors[j], colors[j+1] = colors[j+1], colors[j]
					swapped = true
			//		fmt.Printf(" %d,%d", colors[i], colors[j])
					ws.WriteRaw(colors)	// 要素を入れ替えが生じたら、現在の配列状態をLED群に転送
					time.Sleep(wait)
				}
			//	fmt.Printf("\n")
			}
			if !swapped {
    	        break	// ソート対象のデータが無くなったら、ここで処理を打ち切り。
        	}
		}
	}
}

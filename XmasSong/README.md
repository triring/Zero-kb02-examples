# XmasSong

<!-- pandoc -f markdown -t html5 README.md -s --embed-resources --standalone -c github-markdown.css -o README.html
 -->

![動作画面](./images/DSCN1616_800x600.jpg)

マイクロパッド [zero-kb02](https://github.com/sago35/tinygo_keeb_workshop_2024/blob/main/buildguide.md) のLEDをクリスマスの定番カラーである赤・緑・白で点滅させます。  
また、BGMとして、AMラジオからクリスマスソングが流れます。  

## ハードの追加

ハードの改造は不要です。  
PWM出力が可能なGPIO端子に、十数センチ程度の導電線を接続するだけで、AMラジオから音楽が流れます。  
このデモでは、GPIO15に、導線を接続しています。
この導線の近くにAMラジオを配置し、受信周波数を999KHzに設定して下さい。  
微弱電波を送出するためのパッケージ `transmitter` については、以下のリポジトリをご覧ください。  

[https://github.com/triring/transmitter](https://github.com/triring/transmitter)

設定を変更することで、FM波の微弱電波を送出することも可能です。  

### コンパイル方法  

必要に応じて、modファイルを作成し、`go mod tidy` で必要な追加パッケージを導入して下さい。  

```bash
> go mod init main
go: creating new go.mod: module main
go: to add module requirements and sums:
        go mod tidy
> go mod tidy
go: finding module for package github.com/triring/transmitter
go: finding module for package github.com/tinygo-org/pio/rp2-pio/piolib
go: finding module for package github.com/tinygo-org/pio/rp2-pio
go: finding module for package github.com/triring/transmitter/music
go: found github.com/tinygo-org/pio/rp2-pio in github.com/tinygo-org/pio v0.3.0
go: found github.com/tinygo-org/pio/rp2-pio/piolib in github.com/tinygo-org/pio v0.3.0
go: found github.com/triring/transmitter in github.com/triring/transmitter v0.0.0-20260918092151-0afe3a16022d
go: found github.com/triring/transmitter/music in github.com/triring/transmitter v0.0.0-20260918092151-0afe3a16022d
```

ソースコードは、[main.go](main.go) です。  
このソースコードのあるディレクトリに移動して、以下のコマンドを実行して下さい。コンパイルが完了すると、生成した実行用バイナリがマイコンボードに転送されます。  

```bash
> tinygo flash -target=pico -size short . -monitor
```

また、実行用バイナリを転送できない場合は、以下のコマンドで、実行用バイナリを作成し、手作業で、実行用バイナリをzero-kb02に転送して下さい。  

```bash
> tinygo build -o XmasSong.uf2 -target=pico -size short .
```


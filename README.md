# surface-texture-generator

タイル状に繰り返し並べられる路面テクスチャーを生成するコマンドラインツールです。`roadtex` に設定 JSON を渡すと、Albedo、Normal、Metallic Smoothness、AO の各マップが PNG 形式で出力されます。

## 主な機能

- 手続き生成または画像 (PNG、JPEG、TGA) から舗装の下地を作成
- 車線や路肩の幅、実線や破線の配置を指定
- タイヤ跡、油汚れ、区画線の摩耗や剥がれ、水たまり、ひび割れを表現

## ビルド

Go 1.27.5 以降が必要です。次のコマンドを実行すると、`bin` ディレクトリーに実行ファイル (Windows では `roadtex.exe`) が作成されます。

```sh
go build -o bin/ ./cmd/roadtex
```

## 使い方

### プリセットから道路を生成する

以下は `bin` ディレクトリーを `PATH` に追加した場合の実行例です。

```sh
roadtex preset list
roadtex preset show mountain-no-overtaking > road.json
roadtex generate --config road.json --out-dir out
```

設定 JSON の文字コードは UTF-8 です。Windows PowerShell 5.1 の `>` は UTF-16 で書き出すため、2 行目は PowerShell 7 以降またはコマンドプロンプトで実行してください。

引数の一覧は `roadtex --help` で確認できます。

### 下地のみを生成する

区画線や路肩を含まない、縦横に繰り返せる舗装を生成します。次の内容を `ground.json` として保存してください。

```json
{
  "schemaVersion": 1,
  "sizeMeters": { "u": 1.0, "v": 1.0 }
}
```

```sh
roadtex generate-surface --config ground.json --out-dir ground
```

## ドキュメント

- [設定 JSON と道路の構成](docs/configuration.md) では、車線、路肩、区画線の配置や、出力解像度、PNG の圧縮レベルと並列数の指定方法を説明します。
- [Unity の Detail Maps](docs/unity.md) では、道路に細かな模様を重ねる手順を説明します。

### 下地の表現

| ガイド | 目的 |
|---|---|
| [下地の基本設定](docs/surface/README.md) | 下地の実寸や生成方法を選ぶ |
| [画像の継ぎ目](docs/surface/seam-blending.md) | 画像を繰り返したときの境界を目立たなくする |
| [粒の凹凸補間](docs/surface/height-interpolation.md) | 格子状の折れ目を減らす |
| [粒の色相ばらつき](docs/surface/speck-hue-variation.md) | 赤みや青みのある粒を混ぜる |
| [石の形からの下地生成](docs/surface/stones.md) | 骨材の形や露出度を調整する |
| [下地のムラ](docs/surface/variations.md) | 色や光沢に広い範囲の変化を付ける |

### 路面の劣化と状態

| ガイド | 目的 |
|---|---|
| [劣化の基本設定](docs/weathering/README.md) | 区画線の摩耗や退色を調整する |
| [タイヤ跡と油汚れ](docs/weathering/tire-tracks.md) | 車輪が通る位置に轍を作り、車線の中央に油汚れを付ける |
| [濡れた路面と水たまり](docs/weathering/puddles.md) | 路面を濡らし、低い場所に水をためる |
| [区画線の剥がれと凹凸のならし](docs/weathering/line-peeling.md) | 塗膜の剥がれや、塗膜で凹凸がならされた表面を表現する |
| [ひび割れ](docs/weathering/cracks.md) | 亀甲状のひび割れを加える |

## テスト

```sh
go test ./...
```

PNG への変換と保存にかかる時間を、並列数ごとに同じ条件 (新規作成 1 回、上書き 2 回) で比較できます。

```sh
go test ./internal/roadcli -run '^$' -bench '^BenchmarkWriteMaps$' -benchtime 3x -benchmem
```

## ライセンス

Copyright (c) 2026 MitarashiDango

本ソフトウェアは [Apache License 2.0](LICENSE) のもとで提供されます。

# surface-texture-generator

## これはなに？

タイル状に繰り返し並べられる路面テクスチャーを生成するコマンドラインツールです。設定 JSON を読み込み、Albedo、Normal、Metallic Smoothness、AO などのマップを PNG 形式で出力します。

道路テクスチャー向けの実行ファイル `roadtex` を提供します。区画線のない下地のみのテクスチャーも生成できます。

下地は手続き生成と画像 (PNG、JPEG、TGA) のどちらからでも作成できます。画像は継ぎ目が出ないように加工したうえで、実寸に合わせて並べます。下地の上には区画線 (実線、破線) と、劣化 (摩耗、退色、タイヤ跡、濡れた路面) を重ねます。区画線の摩耗は画像 (摩耗マスク) で場所ごとに変えられます。

## ビルド

Go 1.27.5 以降が必要です。次のコマンドを実行すると、`bin` ディレクトリーに実行ファイル (Windows では `roadtex.exe`) が作成されます。

```sh
go build -o bin/ ./cmd/roadtex
```

## 使い方

以下は `bin` ディレクトリーを `PATH` に追加した場合の実行例です。

```sh
roadtex preset list
roadtex preset show mountain-no-overtaking > road.json
roadtex generate --config road.json --out-dir out
```

設定 JSON の文字コードは UTF-8 です。Windows PowerShell 5.1 の `>` は UTF-16 で書き出すため、2 行目は PowerShell 7 以降またはコマンドプロンプトで実行してください。

引数の一覧は `roadtex --help` で確認できます。

### 下地のみの生成

`generate-surface` は、区画線や路肩を含まない下地のみのテクスチャーを生成します。縦と横のどちらに並べても継ぎ目が出ないため、道路に重ねる細部の模様や、駐車場などの舗装に使用できます。

```json
{
  "schemaVersion": 1,
  "sizeMeters": { "u": 1.0, "v": 1.0 },
  "seed": 42,
  "surface": {
    "grainMillimeters": 2.0,
    "height": { "source": "noise", "style": "aggregate" }
  }
}
```

```sh
roadtex generate-surface --config ground.json --out-dir out --maps normal,detail-albedo
```

| 項目 | 既定値 | 内容 |
|---|---|---|
| `sizeMeters` | 1 m 四方 | 1 枚のテクスチャーが表す実寸 |
| `seed` | 42 | 模様のシード値 |
| `surface` | `generate` と同じ | 下地の設定 (書式は `generate` と共通) |

`surface.grainMillimeters` は、手続き生成の粒の大きさ (1〜50 mm、既定値 8 mm) です。`generate` でも指定できます。面の傾きを保つため、凹凸の高さも粒の大きさに比例して変化します。粒が 8 mm より小さい場合は、生成できる面積の上限 (2000 平方メートル) が粒の面積に比例して小さくなります。たとえば、2 mm では 125 平方メートルです。

#### Unity の Detail Maps での使用

`detail-albedo` は、Unity の Standard シェーダーの Detail Albedo x2 に設定するマップです。乗算時の平均が 1 倍になるよう調整されるため、重ねても元のテクスチャーの明るさはほとんど変わりません。リニアカラースペースのプロジェクトで使用してください。

1. Detail Albedo x2 に `_detailAlbedo.png` を、Secondary Maps の Normal Map に `_normal.png` を設定します。
2. Secondary Maps の Tiling で、X に `roadWidthMeters / sizeMeters.u`、Y に `tileLengthMeters / sizeMeters.v` を設定します。各値は、`generate` と `generate-surface` が出力する JSON で確認できます。

## テスト

```sh
go test ./...
```

## ライセンス

MIT License

\*全文は [LICENSE](LICENSE) を参照してください。

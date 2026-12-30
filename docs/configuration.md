# 設定 JSON と道路の構成

[基本の使い方](../README.md) で保存した `road.json` を編集するか、次の例を UTF-8 で保存してください。`generate` では車線と区画線を指定します。舗装のみを生成する場合は [下地の基本設定](surface/README.md) を参照してください。

## 2 車線の道路を作る

```json
{
  "schemaVersion": 1,
  "tileLengthMeters": 10,
  "seed": 42,
  "leftShoulder": { "widthMeters": 0.75 },
  "rightShoulder": { "widthMeters": 0.75 },
  "lanes": [
    { "widthMeters": 3 },
    { "widthMeters": 3 }
  ],
  "lines": [
    { "strokes": [{ "type": "solid" }] },
    { "strokes": [{ "type": "dashed", "dashLengthMeters": 5, "dashGapMeters": 5 }] },
    { "strokes": [{ "type": "solid" }] }
  ]
}
```

```sh
roadtex generate --config road.json --out-dir out
```

`schemaVersion` は必須で、値は `1` です。タイルの長さ `tileLengthMeters` は正の値で指定します (既定値 10 m)。模様を比較するときは `seed` (既定値 42) を固定してください。

各ガイドの `surface` と `weathering` の例は設定の一部です。`lanes` と同じ階層に [下地](surface/README.md) や [路面の劣化](weathering/README.md) の設定を追加します。プリセットに同じキーがある場合は、変更する項目のみを書き換えてください。

## 道幅を決める

左路肩、左端の区画線、車線、次の区画線の順に左から並び、最後に右路肩が続きます。例の道幅は路肩 2 本、車線 2 本、区画線 3 本の幅を合わせた 7.95 m です。

- `leftShoulder` と `rightShoulder` の `widthMeters` は各 0.75 m が既定値です。路肩を省くには `0` を指定します。`tint` (-0.5〜0.5、既定値 0.04) を上げると路肩が明るくなります。
- `lanes` には 1 車線以上を指定します。各車線の `widthMeters` は正の値で、既定値は 3 m です。車線に色を重ねるには `surfaceTint` に `color` (例 `"#804040"`) と `strength` (0〜1、既定値 0.7) を指定します。
- `lines` の要素数は車線数より 1 つ多くします。区画線を描かない境界にも `{ "strokes": [] }` を置きます。

## 区画線を描く

`lines` の各要素で `strokes` に線を左から順に並べます。複線の場合は `spacingsMeters` に隣り合う線の中心間の距離を、線の本数より 1 つ少ない個数で指定します。次の例で中央の境界を置き換えると、幅 0.15 m の黄色い実線が 0.10 m の隙間を空けて並びます。

```json
{
  "strokes": [
    { "type": "solid", "color": "#E8A820" },
    { "type": "solid", "color": "#E8A820" }
  ],
  "spacingsMeters": [0.25]
}
```

| 線ごとの項目 | 既定値 | 内容 |
|---|---|---|
| `type` | `solid` | 実線は `solid`、破線は `dashed`、描かない場合は `none` |
| `color` | `#FFFFFF` | 塗料の色 |
| `widthMeters` | 0.15 | 線幅 (m、0 以上) |
| `paintThicknessFactor` | 1 | 塗膜の厚さに掛ける倍率 (0 以上) |
| `dashLengthMeters` | 5 | 破線の塗る部分の長さ (m、正の値) |
| `dashGapMeters` | 5 | 破線の空白の長さ (m、正の値) |
| `dashOffsetMeters` | 2.5 | 破線位置のずれ (m) |

破線をタイルの境界でつなぐには、塗る部分と空白の長さの合計でタイルの長さを割り切れるようにします。

## 実寸と解像度

`--width` は U 方向 (幅)、`--height` は V 方向 (進行方向) のピクセル数です。どちらも 16〜8192 の整数で、既定値は 1024 です。各方向の実寸をピクセル数で割ると、1 ピクセルの大きさが分かります。

例の 7.95 × 10 m の道路を 1024 × 1024 で生成すると、1 ピクセルは約 7.8 × 9.8 mm です。細い線や小さな石を見せるには解像度を上げます。近景の細部のみを補う場合は、[Unity の Detail Maps](unity.md) も利用できます。

## PNG の圧縮レベル

`generate` と `generate-surface` では、`--png-compression` で出力するすべてのマップの圧縮レベルを指定できます。省略時は `default` が適用されます。どの設定でも、PNG を読み込んだときの画素値はアルファチャンネルを含めて同じです。

| 指定値 | 用途 |
|---|---|
| `default` | 標準の圧縮設定で保存します。 |
| `fast` | 圧縮速度を優先します。生成結果を繰り返し確認するときに便利です。 |
| `best` | 圧縮率を優先します。保存に時間がかかる場合があります。 |
| `none` | 無圧縮で保存します。通常はファイルサイズが大きくなります。 |

保存時間とファイルサイズは画像の内容や保存先によって変わります。`--png-workers` と併用できます。

```sh
roadtex generate --config road.json --out-dir preview --png-compression fast --png-workers 2
```

## PNG 出力の並列数

`generate` と `generate-surface` では、`--png-workers` に同時に変換・保存するマップの上限を 1 以上の整数で指定します。既定値は 2 です。出力するマップの枚数より大きな値を指定しても、並列数はその枚数までです。

```sh
roadtex generate --config road.json --out-dir out --png-workers 4
```

並列数を増やすと、複数の画像を同時に保持するため、メモリー使用量が増えます。変換後の画素データだけで、1 枚あたり 4096 × 4096 では 64 MiB、8192 × 8192 では 256 MiB を使用します。メモリー使用量を抑えるには `--png-workers 1` で 1 枚ずつ出力してください。描画の並列数や PNG の圧縮設定は変わりません。

保存エラーがワーカー間で共有されると、それ以降は新たなマップが割り当てられません。すでに割り当てられたマップの処理がすべて終わってから、エラーが報告されます。出力済みのファイルは残り、`--overwrite` で上書きしたファイルは元に戻りません。

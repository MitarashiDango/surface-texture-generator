# 路面の劣化と状態

[道路の設定 JSON](../configuration.md) の `weathering` で路面全体の状態を指定します。`generate` 専用の設定です。

## 区画線の摩耗と退色

次の例では、摩耗で下地が透け、塗料の色があせます。新しい線を描くには、摩耗、退色、縁の退色をすべて `0` にし、タイヤ跡や摩耗マスクによる追加の摩耗も無効にします。

```json
{
  "weathering": {
    "lineWear": 0.4,
    "lineFade": 0.2,
    "lineEdgeFade": 0.1,
    "lineEdgeFadeWidthMillimeters": 8
  }
}
```

| 項目 | 既定値 | 内容 |
|---|---|---|
| `lineWear` | 0.15 | 摩耗の度合い (0〜1)。1 では塗膜がなくなる |
| `lineFade` | 0.08 | 塗料が退色する強さ (0〜1) |
| `lineEdgeFade` | 0.08 | 線の縁が退色する強さ (0〜1) |
| `lineEdgeFadeWidthMillimeters` | 8 | 縁の退色が及ぶ幅 (mm、0 以上) |
| `paintThicknessMillimeters` | 3.5 | 塗膜の厚さ (mm、0 以上)。各線の `paintThicknessFactor` を掛けて使用する |
| `tireTrackMarkingWearStrength` | 0.5 | タイヤ跡による追加の摩耗の強さ (0〜1) |

## 線ごとに変える

`lines` 内の `strokes` の各要素に `weatheringOverride` を追加すると、その線のみ摩耗と退色を変更できます。`"weatheringOverride": { "wear": 0.3, "fade": 0.1 }` のように両方の値を 0〜1 で指定してください。

場所ごとに摩耗を増やすには、同じ要素に `wearMask` を追加します。`image.path` に画像のパスを指定すると、既定では明るい部分ほど摩耗が増えます。画像の値に `strength` (0〜1、既定値 1) を掛けて加算し、合計を 1 までに制限します。`lengthMeters` は画像 1 枚の長さです (正の値、既定値はタイルの長さ)。

## 表現を組み合わせる

- [タイヤ跡と油汚れ](tire-tracks.md) で轍を作り、[水たまり](puddles.md) の水位を調整すると、轍に沿って水がたまります。
- [塗膜の剥がれ](line-peeling.md) で、摩耗した塗膜の残り方を変えられます。
- [ひび割れ](cracks.md) は下地と区画線の両方に現れます。

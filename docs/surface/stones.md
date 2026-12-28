# 石の形からの下地生成

`surface.height.source` を `stones` にすると、石 (骨材) の形から [下地](README.md) の高さが決まります。手続き生成では石ごとに色が変わり、頂部は Smoothness が高く、隙間は暗く AO が低くなります。画像を指定した項目には画像の値が使用されます。

## 設定例

```json
{
  "surface": {
    "grainMillimeters": 8.0,
    "color": { "source": "procedural", "baseColor": "#4A4844", "brightSpeckAmount": 0.05, "darkSpeckAmount": 0.04 },
    "height": { "source": "stones", "intensity": 1.0, "exposure": 0.7 }
  }
}
```

## 設定項目

| 項目 | 既定値 | 内容 |
|---|---|---|
| `intensity` | 1.0 | 高さに掛ける倍率 (0 以上) |
| `exposure` | 0.7 | 石の頂部を覆う結合材が剥がれて、石の色が見える度合い (0〜1)。0 では石の色が見えず、大きいほど高い頂部が削られて平らになる |

次の項目は、`stones` では石の大きさと色を表します。

| 項目 | 内容 |
|---|---|
| `grainMillimeters` | 大きい石を並べる間隔。その隙間には、約 2.6 分の 1 の間隔で細かい石が並ぶ |
| `color.baseColor` | 石と隙間を合わせた全体の平均色 |
| `color.brightSpeckAmount` | 明るい石の個数の割合 |
| `color.darkSpeckAmount` | 暗い石の個数の割合 |

## 石の形を見せる

石 1 個が 4 ピクセル程度以上になる解像度を目安にします。2 ピクセル以下では石の形が平均され、Normal が平坦に見えます。

`mountain-no-overtaking-stones` では `--width 4096 --height 4096` を指定すると、8 mm の石が約 4.1 × 3.3 ピクセルになります。低解像度の道路に近景用の石の模様を重ねるには [Unity の Detail Maps](../unity.md) を使用します。

## 明るさと生成時間

- 環境光のみで暗く見える場合は、マテリアルの Occlusion の強さを下げてください。
- 明るい `baseColor` ではリニア値の上限が 1 のため、平均色が指定より暗くなる場合があります。
- `noise` より生成に時間がかかります。特に 1 ピクセルが石より大きい場合は、生成面積が広いほど時間がかかります。

# 下地の基本設定

`generate` と `generate-surface` では同じ `surface` を使用します。[道路](../configuration.md) に適用するときは、下の例から `surface` のみを `road.json` にコピーしてください。

## 下地のみを生成する

`generate-surface` は、区画線や路肩を含まない下地のみのテクスチャーを生成します。縦と横のどちらに並べても継ぎ目が出ないため、道路に重ねる細部の模様や、駐車場などの舗装に使用できます。

次の内容を UTF-8 で `ground.json` に保存します。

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

`schemaVersion` は必須で、値は `1` です。`sizeMeters.u` (幅) と `sizeMeters.v` (長さ) は正の値で指定します。

| 項目 | 既定値 | 内容 |
|---|---|---|
| `sizeMeters` | 1 m 四方 | 1 枚のテクスチャーが表す実寸 |
| `seed` | 42 | 模様のシード値 |
| `surface` | `generate` と同じ | 下地の設定 (書式は `generate` と共通) |

`detail-albedo` は下地のみを生成するときに指定できます。[Unity の Detail Maps](../unity.md) で道路に重ねると、近景の細部を補えます。

## 生成方法を選ぶ

次の 4 項目は、指定するときにそれぞれ `source` が必要です。項目ごと省略すると、表の既定値が使用されます。

| 項目 | 既定の `source` | 選択肢 |
|---|---|---|
| `color` | `procedural` | 手続き生成 (`baseColor` の既定値は `#4A4844`) または `image` |
| `height` | `noise` (色が画像の場合は `luminance`) | ノイズ、`stones`、`image`、色画像の輝度を使用する `luminance`、平坦な `none` |
| `smoothness`、`ao` | `procedural` | 手続き生成または `image` |

`height.source` が `noise` の場合、`style` は `standard` (既定値)、`smooth`、`aggregate`、`coarse`、`worn`、`concrete` から選べます。`intensity` は高さに掛ける倍率です (0 以上、既定値 1)。

## 粒の大きさと生成面積

`surface.grainMillimeters` は、手続き生成の粒の大きさ (1〜50 mm、既定値 8 mm) です。面の傾きを保つため、凹凸の高さも粒の大きさに比例して変化します。粒が 8 mm より小さい場合は、生成できる面積の上限 (2000 平方メートル) が粒の面積に比例して小さくなります。たとえば、2 mm では 125 平方メートルです。

道路では道幅とタイルの長さの積、下地のみの場合は `sizeMeters.u` と `sizeMeters.v` の積が生成面積です。

## 表現を調整する

- [舗装のグルービング (縦溝・横溝)](grooving.md)
- [画像の継ぎ目](seam-blending.md)
- [粒の凹凸補間](height-interpolation.md)
- [粒の色相ばらつき](speck-hue-variation.md)
- [石の形からの下地生成](stones.md)
- [下地のムラ](variations.md)

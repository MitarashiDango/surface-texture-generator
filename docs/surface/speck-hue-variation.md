# 粒の色相ばらつき

[下地](README.md) の手続き生成で、明るい粒と暗い粒に赤みや青みを付けます。

## 設定例

```json
{
  "surface": {
    "color": { "source": "procedural", "brightSpeckAmount": 0.06, "darkSpeckAmount": 0.04, "speckHueVariation": 1.0 }
  }
}
```

## 設定項目

| 項目 | 既定値 | 内容 |
|---|---|---|
| `brightSpeckAmount` | 0.015 | 明るい粒が占める面積の割合 (0〜1) |
| `darkSpeckAmount` | 0.008 | 暗い粒が占める面積の割合 (0〜1)。`brightSpeckAmount` との合計は 1 以下 |
| `speckHueVariation` | 0 | 色相ばらつきの強さ (0〜5)。1 では、粒の色 (リニア値) について赤が最大 ±5 %、青が最大 ∓7 % 変わる |

プリセット `mountain-no-overtaking-speck-hue` は、`mountain-no-overtaking` に `speckHueVariation` として 3.0 を指定した設定です。

## 色の違いを目立たせる

`speckHueVariation` を上げると、赤が増える粒では青が減り、青が増える粒では赤が減ります。緑と粒のない場所の色は変わりません。粒が少ない場合は、例のように明るい粒と暗い粒の割合も増やします。

明るい `baseColor` では赤や青のリニア値が 1 を超えると 1 に制限されるため、平均色が暗くなる場合があります。

[石の形から下地を生成する](stones.md) 場合、色相は石ごとに決まり、`speckHueVariation` は使用されません。

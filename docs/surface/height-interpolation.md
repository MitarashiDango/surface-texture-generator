# 粒の凹凸補間

[下地](README.md) の `surface.height.source` が `noise` のとき、粒の間隔で並んだ高さをつなぐ方法を `interpolation` で選べます。

## 設定例

```json
{
  "surface": {
    "height": { "source": "noise", "style": "standard", "interpolation": "cubic" }
  }
}
```

## 設定項目

| 値 | 内容 |
|---|---|
| `linear` (既定値) | 隣り合う高さの間を直線で結ぶ。1 ピクセルが粒より小さい出力では、傾きの変わる場所が格子状の折れ目として Normal に現れる |
| `cubic` | 隣り合う高さの間を滑らかな曲線 (Catmull-Rom スプライン) で結ぶ |

## 格子状の折れ目を減らす

粒 1 個が約 8 ピクセル以上の場合は `cubic` を試してください。4 ピクセル以下では折れ目を減らす効果はほとんどありません。たとえば `mountain-no-overtaking` の粒は 4096 × 4096 でも約 4.1 × 3.3 ピクセルです。

`cubic` では凹凸が強くなる傾向があります。弱めるには `surface.height.intensity` を下げてください。

## ほかの設定への影響

Normal と手続き生成の色が変わります。高さによって [水たまり](../weathering/puddles.md) や [塗膜の剥がれ](../weathering/line-peeling.md) の範囲も変わり、Smoothness や AO に影響する場合があります。

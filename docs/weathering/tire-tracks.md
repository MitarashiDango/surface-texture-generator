# タイヤ跡と油汚れ

[路面の設定](README.md) で `weathering.tireTrackWear` を上げると各車線にタイヤ跡が 2 本現れます。`oilStain` は車線の中央に油汚れの帯を加えます。

## 設定例

```json
{
  "weathering": {
    "tireTrackWear": 0.6,
    "tireTrack": {
      "wanderMeters": 0.15,
      "unevenness": 0.8,
      "smoothnessBoost": 0.10,
      "flattening": 0.3,
      "rutDepthMillimeters": 10.0,
      "exposureBoost": 0.3
    },
    "oilStain": 0.6
  }
}
```

## 設定項目

| 項目 | 既定値 | 内容 |
|---|---|---|
| `tireTrackWear` | 0 | タイヤ跡の濃さ (0〜1) |
| `tireTrack.widthMeters` | 1.08 | タイヤ跡 1 本の幅 (m、正の値) |
| `tireTrack.spacingMeters` | 1.70 | 左右のタイヤ跡の中心間の距離 (m、0 以上) |
| `tireTrack.color` | `#0D0D0F` | タイヤ跡の色 |
| `tireTrack.opacity` | 0.30 | 色の不透明度 (0〜1) |
| `tireTrack.wanderMeters` | 0 | タイヤ跡の中心が左右に動く最大距離 (m、0 以上) |
| `tireTrack.unevenness` | 0 | 濃さのムラの強さ (0〜1)。1 では、濃さが場所によって 0〜2 倍の範囲で変わる |
| `tireTrack.smoothnessBoost` | 0 | Smoothness に加算する量 (0〜1) |
| `tireTrack.flattening` | 0 | 凹凸を減らす割合 (0〜1)。AO も同じ割合で 1 に近づく |
| `tireTrack.rutDepthMillimeters` | 0 | 轍 (わだち) の深さ (mm、0 以上) |
| `tireTrack.exposureBoost` | 0 | 石の露出度 (`surface.height.exposure`) に加算する量 (0〜1)。`surface.height.source` が `stones` の場合のみ有効 |
| `oilStain` | 0 | 油汚れの濃さ (0〜1)。すべての車線に同じ強さで現れる |

プリセット `mountain-no-overtaking-tire-tracks` は、`mountain-no-overtaking` の `tireTrackWear` を 0.6 に変更し、この例の項目のうち `exposureBoost` 以外を追加した設定です。

## 車線ごとの調整

`smoothnessBoost`、`flattening`、`rutDepthMillimeters`、`exposureBoost` は、タイヤ跡の濃さが 1 の場所での値です。変化量は濃さに比例します。濃さは、`tireTrackWear` と車線の `tireTrackWearBoost` の合計 (上限 1) をタイヤ跡の中心値とし、中心から離れるほど小さくなります。合計が 0 の車線には、`oilStain` 以外の変化は現れません。

車線の `tireTrack` は道路全体の `weathering.tireTrack` を置き換えます。`widthMeters`、`spacingMeters`、`color`、`opacity` は必須です。省略した残りの項目は 0 になります。

## 轍と油汚れ

[水たまり](puddles.md) がない場合、轍の深さは Normal の傾きにのみ現れます。`unevenness` のムラは、轍の深さには反映されません。`tireTrackMarkingWearStrength` による区画線の摩耗には、蛇行とムラのどちらも反映されません。

油汚れは、色を暗くするほか、Smoothness を上げます。`surface.height.source` が `stones` の場合は、石の露出度も下げます。`oilStain` が 1 の場合、Smoothness は最大 0.08 上がり、露出度は最大 0.35 下がります。

## タイルの長さによる制約

蛇行、ムラ、油汚れは、タイルを並べたときに V 方向 (進行方向) の境界でつながるように生成されます。タイルの長さが短い場合は、次の変化が V 方向に現れなくなります。

| タイルの長さ | V 方向に現れなくなる変化 |
|---|---|
| 4.95 m 未満 | 蛇行。タイヤ跡の中心位置が、タイル全体で一様にずれる |
| 4.5 m 未満 | `unevenness` のうち、幅の広いムラ |
| 3.75 m 未満 | `unevenness` の細い筋のムラと、油汚れのムラ |

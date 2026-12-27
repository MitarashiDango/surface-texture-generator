# surface-texture-generator

## これはなに？

タイル状に繰り返し並べられる路面テクスチャーを生成するコマンドラインツールです。設定 JSON を読み込み、Albedo、Normal、Metallic Smoothness、AO などのマップを PNG 形式で出力します。

道路テクスチャー向けの実行ファイル `roadtex` を提供します。区画線のない下地のみのテクスチャーも生成できます。

下地は手続き生成と画像 (PNG、JPEG、TGA) のどちらからでも作成できます。画像は継ぎ目が出ないように加工したうえで、実寸に合わせて並べます。下地の上には区画線 (実線、破線) と、劣化 (摩耗、塗膜の剥がれ、退色、タイヤ跡、油汚れ、濡れた路面、水たまり、ひび割れ) を重ねます。区画線の摩耗は画像 (摩耗マスク) で場所ごとに変えられます。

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

### 画像の継ぎ目

下地に使用する画像は、両端を帯状に重ねてつなぎ、並べたときに継ぎ目が出ないように加工します。`surface.seamBlend` で、つなぐ方向と重ねる幅を変えられます。`generate` と `generate-surface` のどちらでも指定できます。

```json
"surface": {
  "color": { "source": "image", "image": { "path": "asphalt.png" } },
  "imageSizeMeters": { "u": 2.0, "v": 2.0 },
  "seamBlend": { "u": true, "v": true, "overlapRatio": 0.15 }
}
```

| 項目 | 既定値 | 内容 |
|---|---|---|
| `u`、`v` | `true` | U 方向と V 方向のそれぞれで、両端を重ねてつなぐかどうか |
| `overlapRatio` | 0.15 | 重ねる幅が画像の幅または高さに占める割合 (0 より大きく 0.5 以下) |

重ねた帯の中では、両端の模様を混ぜず、1 本の境界線で一方の端からもう一方の端へ切り替えます。模様を混ぜると、ひび割れなどの線が二重に写り、帯がぼやけて見えるためです。境界線は、両端の模様の差が小さい場所を通ります。帯の明るさや高さの平均は、一方の端からもう一方の端にかけて少しずつ変化します。そのため、両端の明るさが異なる画像でも、その差が段差として現れることはありません。

ひび割れのように帯を横切る線は、境界線で途切れる場合があります。`overlapRatio` を変更すると、境界線が通る位置が変わります。

色、高さ、Smoothness、AO に別々の画像を指定しても、色と凹凸の模様がずれないように、すべての画像を同じ境界線で切り替えます。境界線の位置は、色、高さ、Smoothness、AO の順で最初に指定されている画像から決まります。

### 石の形からの下地生成

`surface.height.source` を `stones` にすると、舗装に含まれる石 (骨材) の形から高さを生成します。手続き生成の色、Smoothness、AO も石の配置に連動します。石ごとに明るさと色相が変わり、石の頂部は Smoothness が高く、石どうしのすき間は暗く AO が低くなります。画像を指定した項目では、画像の値をそのまま使用します。`generate` と `generate-surface` のどちらでも指定できます。

```json
"surface": {
  "grainMillimeters": 8.0,
  "color": { "source": "procedural", "baseColor": "#4A4844", "brightSpeckAmount": 0.05, "darkSpeckAmount": 0.04 },
  "height": { "source": "stones", "intensity": 1.0, "exposure": 0.7 }
}
```

| 項目 | 既定値 | 内容 |
|---|---|---|
| `intensity` | 1.0 | 高さに掛ける倍率 (0 以上) |
| `exposure` | 0.7 | 石の頂部を覆う結合材がはがれて、石の色が見える度合い (0〜1)。0 では石の色が見えず、大きいほど高い頂部が削られて平らになる |

次の項目は、`stones` では石の大きさと色を表します。

| 項目 | 内容 |
|---|---|
| `grainMillimeters` | 大きい石を並べる間隔。そのすき間には、約 2.6 分の 1 の間隔で細かい石が並ぶ |
| `color.baseColor` | 石とすき間を合わせた全体の平均色 |
| `color.brightSpeckAmount` | 明るい石の個数の割合 |
| `color.darkSpeckAmount` | 暗い石の個数の割合 |

プリセット `mountain-no-overtaking-stones` は、`mountain-no-overtaking` の色と高さをこの例の値に変更した設定です。道路の幅は 7.95 m、長さは 10 m のため、8 mm の石 1 個は、4096 × 4096 で約 4.1 × 3.3 ピクセル、1024 × 1024 で約 1.0 × 0.8 ピクセルに当たります。1024 × 1024 では石の形が平均されるため、Normal は `mountain-no-overtaking` より平坦になります。Normal に石の形を現すには、`--width 4096 --height 4096` を指定してください。このときの凹凸は、`mountain-no-overtaking` と同程度です。

石どうしのすき間を暗くするため、手続き生成の AO は平均約 0.73 になり、`noise` の約 0.97 より低くなります。環境光のみが当たる場所で暗く見える場合は、マテリアルの Occlusion の強さを下げてください。

石ごとに明るさが異なっても、色の平均は `baseColor` と一致します。ただし、明るさ (リニア値) が 1 を超える部分は 1 に切り詰められるため、明るい `baseColor` では平均が指定した色より暗くなります。実測した平均の低下は、`#A0A0A0` 以下で 0.2 % 以下、`#D0D0D0` で 1〜5 %、`#FFFFFF` で 13〜18 % です。

Normal に現れる凹凸は、石 1 個 (`grainMillimeters`) に当たるピクセル数で変わります。4 ピクセル以上では、`noise` と同程度、またはそれより大きい凹凸になります。2 ピクセル以下では、石の形が平均されて `noise` より平坦になります。次の表は、粒 8 mm、1024 × 1024 で実測した法線の傾きの平均です。

| 石 1 個の大きさ | `stones` | `noise` (`standard`) |
|---|---|---|
| 16 ピクセル | 13.6° | 7.5° |
| 8 ピクセル | 10.2° | 7.2° |
| 4 ピクセル | 6.3° | 6.7° |
| 2 ピクセル | 2.7° | 5.7° |
| 1 ピクセル | 0.8° | 3.9° |

たとえば、幅 7.5 m、長さ 10 m の道路を 1024 × 1024 で生成すると、1 ピクセルは約 7.3 mm × 9.8 mm になり、8 mm の石 1 個とほぼ同じ大きさです。この解像度の道路の近景で石の形を見せるには、`generate-surface` で作成した `stones` のテクスチャーを、前述の Detail Maps として重ねてください。

生成時間は `noise` より長くなります。この道路の実測では、1024 × 1024 で 4〜5 倍、4096 × 4096 で 3〜4 倍です。1 ピクセルが石より大きい場合は、面積に比例してさらに長くなります。幅 7.5 m、長さ 100 m の道路を 1024 × 1024 で生成した実測では、`noise` の 0.8 秒に対して 16〜18 秒でした。

### 下地のムラ

`surface.variations` を指定すると、下地の色と Smoothness に粒より大きいムラを重ねます。`generate` と `generate-surface` のどちらでも指定でき、画像から作成した下地にも適用できます。省略した場合、ムラは適用されません。

次の例では、30 cm 前後の染み、2 m 前後の広いムラ、進行方向に伸びる筋の 3 種類を重ねます。

```json
"surface": {
  "variations": [
    { "sizeMeters": { "u": 0.3, "v": 0.3 }, "colorStrength": 0.03, "smoothnessStrength": 0.012 },
    { "sizeMeters": { "u": 2.0, "v": 2.5 }, "colorStrength": 0.025, "smoothnessStrength": 0.01 },
    { "sizeMeters": { "u": 0.1, "v": 2.5 }, "colorStrength": 0.02 }
  ]
}
```

| 項目 | 既定値 | 内容 |
|---|---|---|
| `sizeMeters` | 必須 | ムラの大きさ (`u`、`v` とも 0.1 m 以上)。明るい部分と暗い部分が入れ替わる間隔の平均 |
| `colorStrength` | 0 | 明るさの変化の強さ (0〜1)。0.03 では、明るさ (リニア値) の標準偏差が平均の約 3 % |
| `smoothnessStrength` | 0 | Smoothness の変化の強さ (-1〜1)。0.012 では、標準偏差が約 0.012 |

プリセット `mountain-no-overtaking-varied` は、`mountain-no-overtaking` にこの例のムラを追加した設定です。

`smoothnessStrength` が正の場合は明るい部分ほど Smoothness が高くなり、負の場合は低くなります。

ムラを重ねても、明るさと Smoothness の平均は変わりません。変化の標準偏差は、解像度、タイルの大きさ、シード値にかかわらず、指定した強さと一致します。ただし、強さが大きく、明るさや Smoothness が 0〜1 の範囲を超える部分は 0〜1 に切り詰められます。この場合は平均が変わり、実際の変化の強さも指定より小さくなります。

ムラは、タイルを並べたときに境界でつながるように生成されます。そのため、ムラの大きさはわずかに調整されます。また、タイルの大きさ (`generate` では道路の幅とタイルの長さ) に比べて大きいムラは、指定した大きさでは現れず、次の表のようになります。ムラの大きさがタイルの約 2.5 倍以上になる方向には、明るさも Smoothness も変化しません (`generate` における道路の幅方向を除きます)。変化の強さは、ムラが現れない場合を除いて、指定した値のままです。

| ムラの大きさ | `generate` | `generate-surface` |
|---|---|---|
| `u` と `v` の両方がタイルと同程度 | 明るい部分と暗い部分がそれぞれ 1 か所程度現れる | 同左 |
| `u` と `v` の一方のみがタイルより大きい | その方向の端から端まで続く筋になる | 同左 |
| `u` と `v` の両方がタイルの約 1.5 倍以上、約 2.5 倍未満 | 道路の幅方向に明暗が分かれ、進行方向の変化は小さい | U 方向の縞と V 方向の縞を重ねた模様になる |
| `u` と `v` の両方がタイルの約 2.5 倍以上 | 道路の幅方向に明暗が分かれ、進行方向には変化しない | 現れない |

不規則な形のムラにするには、`sizeMeters` をタイルの半分以下にしてください。

ムラを強くするほど、タイルを並べたときの繰り返しが遠景で目立ちます。

### タイヤ跡の変化と油汚れ

`generate` の設定で `weathering.tireTrackWear` を 0 より大きくすると、各車線にタイヤ跡が 2 本現れます。`weathering.tireTrack` に次の項目を追加すると、タイヤ跡を蛇行させたり、タイヤが通る場所の Smoothness、凹凸、高さ、石の露出度を変えたりできます。`weathering.oilStain` を指定すると、車線の中央に油汚れの帯が現れます。省略した項目の変化は適用されません。

```json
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
```

| 項目 | 既定値 | 内容 |
|---|---|---|
| `tireTrack.wanderMeters` | 0 | タイヤ跡の中心が左右に動く最大距離 (m、0 以上) |
| `tireTrack.unevenness` | 0 | 濃さのムラの強さ (0〜1)。1 では、濃さが場所によって 0〜2 倍の範囲で変わる |
| `tireTrack.smoothnessBoost` | 0 | Smoothness に加算する量 (0〜1) |
| `tireTrack.flattening` | 0 | 凹凸を減らす割合 (0〜1)。AO も同じ割合で 1 に近づく |
| `tireTrack.rutDepthMillimeters` | 0 | 轍 (わだち) の深さ (mm、0 以上) |
| `tireTrack.exposureBoost` | 0 | 石の露出度 (`surface.height.exposure`) に加算する量 (0〜1)。`surface.height.source` が `stones` の場合のみ有効 |
| `oilStain` | 0 | 油汚れの濃さ (0〜1)。すべての車線に同じ強さで現れる |

プリセット `mountain-no-overtaking-tire-tracks` は、`mountain-no-overtaking` の `tireTrackWear` を 0.6 に変更し、この例の項目のうち `exposureBoost` 以外を追加した設定です。

`smoothnessBoost`、`flattening`、`rutDepthMillimeters`、`exposureBoost` は、タイヤ跡の濃さが 1 の場所での値です。変化量は濃さに比例します。濃さは、`tireTrackWear` と車線の `tireTrackWearBoost` の合計 (上限 1) をタイヤ跡の中心値とし、中心から離れるほど小さくなります。合計が 0 の車線には、`oilStain` 以外の変化は現れません。

車線の `tireTrack` は、その車線で `weathering.tireTrack` の代わりに使用されます。車線の `tireTrack` で省略した上記の項目は 0 になり、`weathering.tireTrack` の値は引き継がれません。

油汚れは、色を暗くするほか、Smoothness を上げます。`surface.height.source` が `stones` の場合は、石の露出度も下げます。`oilStain` が 1 の場合、Smoothness は最大 0.08 上がり、露出度は最大 0.35 下がります。

蛇行、ムラ、油汚れは、タイルを並べたときに V 方向 (進行方向) の境界でつながるように生成されます。タイルの長さが短い場合は、次の変化が V 方向に現れなくなります。

| タイルの長さ | V 方向に現れなくなる変化 |
|---|---|
| 4.95 m 未満 | 蛇行。タイヤ跡の中心位置が、タイル全体で一様にずれる |
| 4.5 m 未満 | `unevenness` のうち、幅の広いムラ |
| 3.75 m 未満 | `unevenness` の細い筋のムラと、油汚れのムラ |

`weathering.puddles` を指定しない場合、轍は Normal の傾きとしてのみ現れ、ほかのマップが変わることはありません。高さのマップは出力されません。`weathering.puddles` を指定すると、轍に水がたまります (次の節を参照してください)。タイヤ跡の幅 (`tireTrack.widthMeters`) が既定値の 1.08 m の場合は、轍の傾きも、蛇行による色の変化もわずかです。`mountain-no-overtaking-varied` の `tireTrackWear` を 0.6 に変更し、1 項目のみを追加して 1024 × 1024 で生成した実測では、変化は次のとおりでした。

| 追加した項目 | 変化したマップ | 最大変化量 (0〜255 の階調) |
|---|---|---|
| `rutDepthMillimeters`: 3.0 | Normal のみ | 1 |
| `rutDepthMillimeters`: 10.0 | Normal のみ | 3 |
| `wanderMeters`: 0.05 | Albedo のみ | 2 |
| `wanderMeters`: 0.15 | Albedo のみ | 6 |

`unevenness` のムラは、轍の深さには反映されません。`tireTrackMarkingWearStrength` による区画線の摩耗には、蛇行とムラのどちらも反映されません。

最初の設定例のように項目を追加すると、生成時間が長くなります。プリセットの `tireTrackWear` を 0.6 に変更し、4096 × 4096 で 7〜8 回ずつ生成した実測では、生成時間は次の範囲でした。

| プリセット | 追加項目を省略した場合 | 設定例の項目を追加した場合 |
|---|---|---|
| `mountain-no-overtaking` | 3.5〜3.8 秒 | 4.2〜4.8 秒 |
| `mountain-no-overtaking-stones` | 11.9〜16.4 秒 | 16.0〜18.2 秒 |

### 濡れた路面と水たまり

`generate` の設定で `weathering` に次の項目を指定すると、濡れた路面と水たまりを表せます。`wetness` は路面全体を濡らし、`puddles` は水位より低い場所に水をためます。省略した項目の変化は適用されません。

```json
"weathering": {
  "wetness": 0.3,
  "puddles": { "levelMillimeters": -2.5, "undulationMillimeters": 0.9 }
}
```

| 項目 | 既定値 | 内容 |
|---|---|---|
| `wetness` | 0 | 濡れの度合い (0〜1)。路面全体に同じ強さで適用される |
| `puddles.levelMillimeters` | 必須 | 水位 (mm、負の値も指定可)。タイヤ跡と区画線を重ねる前の下地の平均高さを 0 とする |
| `puddles.undulationMillimeters` | 0.9 | 路面の広いうねりにおける高さの標準偏差 (mm、0 以上)。標準偏差がその半分となる細かいうねりとともに下地の高さに加算され、水たまりの位置と形を決める |
| `wetSurface` | `false` | `true` の場合は、色を変えずに、Smoothness を `wetness` が 1 の場合と同じ値に上げる |

プリセット `mountain-no-overtaking-puddles` は、`mountain-no-overtaking-tire-tracks` にこの例の項目を追加した設定です。轍に沿って水がたまり、車線の中央と路肩の大部分は水面より上に残ります。

濡れた場所と水面では、マップが次のように変わります。

| マップ | 濡れた場所 | 水面 |
|---|---|---|
| Albedo | 下地の色が暗くなる。`wetness` が 1 の場合は sRGB 値で 0.8 倍 | 下地の色が sRGB 値で 0.8 倍になる |
| Smoothness | 1 に近づく。`wetness` が 1 の場合は 1 との差が 65 % 縮まる | 0.95 になる |
| Normal | 濡れによる変化はない。`puddles` を指定すると、うねりの傾きが加わる | 平らになる |
| AO | 変わらない | 1 になる |

区画線の色は、濡れても水に沈んでも変わりません。摩耗して下地が透けた部分は、下地が透けた分、暗くなります。

`wetSurface` と `wetness` を併用しても、Smoothness は重ねて上がりません。Smoothness は `wetSurface` のみを指定した場合と同じ値になり、色のみが `wetness` に応じて暗くなります。

#### 水位の決め方

水面からの深さが 0.5 mm 以上の場所は、完全な水面になります。0.5 mm 未満の場所は、深さに比例して水面の状態に近づきます。水面より上の場所も、水面から 2 mm の高さまでは、水面に近いほど強く濡れます。この濡れは、`wetness` が 0 の場合にも現れます。

次の表は、水面より低い場所が路面に占める割合です。`undulationMillimeters` を 0.9 とし、4096 × 4096 で実測しました。

| `levelMillimeters` | `mountain-no-overtaking` | `mountain-no-overtaking-stones` | `mountain-no-overtaking-tire-tracks` |
|---|---|---|---|
| -3.0 | 0.6 % | 0.0 % | 21.8 % |
| -2.0 | 4.6 % | 2.3 % | 30.3 % |
| -1.0 | 19.3 % | 14.0 % | 45.1 % |
| 0 | 47.9 % | 48.3 % | 65.9 % |
| 1.0 | 75.8 % | 80.8 % | 84.1 % |

- 轍がない場合は、水位 0 で路面のおよそ半分が水面より低くなります。`undulationMillimeters` が 0 の場合も同様です。
- 下地の凹凸による高さの標準偏差は、`mountain-no-overtaking` で約 0.7 mm、`mountain-no-overtaking-stones` で約 0.1 mm (1024 × 1024) または約 0.3 mm (4096 × 4096) です。`stones` では凹凸がうねりより小さいため、水たまりの輪郭はうねりの形に近くなります。
- 轍は、`rutDepthMillimeters` にタイヤ跡の濃さを掛けた分低くなります。`mountain-no-overtaking-tire-tracks` では、中心の深さが 6 mm (10 mm × 0.6) です。水をほぼ轍のみにためるには、下地の凹凸とうねりによるくぼみより低く、轍の底より高い水位を指定します。設定例の -2.5 mm では、水面より低い場所は `mountain-no-overtaking-tire-tracks` で 25.5 %、轍のない `mountain-no-overtaking` で 1.8 % です。
- 区画線は、塗膜の厚さ (`paintThicknessMillimeters`、既定値 3.5 mm) の分、下地より高くなります。水面が塗膜の表面より低い場所では、水たまりは区画線の縁で途切れます。区画線の Smoothness の変化も、下地ではなく塗膜表面の高さで決まります。塗膜の表面が水面より 2 mm 以上高い場所の Smoothness は、`puddles` を指定しない場合と同じです。

うねりは、1.5 × 3.0 m の広いうねりと 0.4 × 0.7 m の細かいうねり (いずれも U 方向 × V 方向) を重ねたもので、`surface.variations` のムラと同じ方式で生成されます。タイルを並べたときに V 方向の境界でつながり、うねりがタイルより大きい場合の現れ方は、「下地のムラ」の表にある `generate` 列と同じです。高さの標準偏差は、シード値やタイルの大きさにかかわらず、広いうねりが `undulationMillimeters` の値、細かいうねりがその半分になります。2 種類を合わせた高さの標準偏差は、両者の山と谷の重なり方が変わるため、シード値ごとに異なります。`undulationMillimeters` を 0.9 とし、シード値を 1〜100 に変えて 1024 × 1024 で実測すると、7.95 × 10 m のタイルで 0.95〜1.06 mm、4.3 × 10 m のタイルで 0.92〜1.07 mm でした。

うねりは下地の高さに加算されるため、水面でない場所の Normal にも傾きとして現れます。水たまりのない水位を指定し、`mountain-no-overtaking` を 4096 × 4096 で生成した実測では、Normal の変化は、`undulationMillimeters` が 0.9 の場合に最大 2 階調、5.0 の場合に最大 11 階調でした。水面の高さはタイル全体で一定のため、完全な水面の Normal は、水たまりの縁を除いて、うねりの大きさにかかわらず平らな面の値 (128、128、255) になります。`puddles` を指定しない場合、うねりは加算されません。

`wetness` の指定では、生成時間はほとんど変わりません。`puddles` を指定すると、うねりの生成と、変化が細かくなったマップの PNG 圧縮に時間がかかるため、長くなります。`undulationMillimeters` が 0 の場合も、PNG 圧縮に時間がかかる分、生成時間が長くなります。設定例の値を追加し、4096 × 4096 で 8 回ずつ生成した実測の中央値は次のとおりです。

| プリセット | 追加項目を省略した場合 | `wetness` のみ | `wetness` と `puddles` |
|---|---|---|---|
| `mountain-no-overtaking` | 3.8 秒 | 3.8 秒 | 4.3 秒 |
| `mountain-no-overtaking-tire-tracks` | 5.0 秒 | 4.9 秒 | 5.3 秒 |

### 区画線の塗膜の剥がれ

`generate` の設定で `weathering` に次の項目を指定すると、区画線の塗膜の剥がれと、塗膜によって下地の凹凸がならされた表面を表せます。省略した項目の変化は適用されません。

```json
"weathering": {
  "lineWear": 0.4,
  "linePeeling": 1.0,
  "paintLeveling": 0.8
}
```

| 項目 | 既定値 | 内容 |
|---|---|---|
| `linePeeling` | 0 | 区画線の摩耗のうち、剥がれとして表す割合 (0〜1)。0 では塗膜の全体が同じ割合で透け、1 では塗膜が残る場所となくなる場所に分かれる |
| `paintLeveling` | 0 | 塗膜が下地の凹凸をならす度合い (0〜1)。1 では、塗膜が完全に残っている場所の表面が平らになる |

2 項目はすべての線に共通の設定です。`weatheringOverride` では指定できません。

プリセット `mountain-no-overtaking-peeling` は、`mountain-no-overtaking-tire-tracks` の `lineWear` を 0.4 に変更し、`linePeeling` と `paintLeveling` をこの例の値で追加した設定です。

各項目を指定すると、マップが次のように変わります。

| マップ | `linePeeling` | `paintLeveling` |
|---|---|---|
| Albedo | 塗膜がなくなった場所が下地の色になる | 変わらない |
| Smoothness | 塗膜がなくなった場所が下地の値になる | 変わらない |
| Normal | 塗膜が残る場所となくなる場所の境界に、塗膜の厚さの段差が現れる | 塗膜の表面の傾きが小さくなる |
| AO | 変わらない | 塗膜が残る場所で 1 に近づく |

`weathering.puddles` を指定した場合は、塗膜の表面の高さが変わるため、区画線の上で水がたまる範囲も変わります。

#### 摩耗と剥がれの関係

剥がれる量は、摩耗の値で決まります。`linePeeling` を指定しても、塗膜が残る割合の平均は `1 − 摩耗` のまま変わりません。たとえば、`lineWear` が 0.4 の場合は平均 60 % の塗膜が残ります。`lineWear`、`weatheringOverride.wear`、摩耗マスク、`tireTrackMarkingWearStrength` の意味も変わらず、摩耗の値が大きい場所ほど多く剥がれます。摩耗が 0 の場所は剥がれず、1 の場所では塗膜がすべてなくなります。ただし、下地の高さが道路の幅方向に偏っている場合は、「剥がれる場所」に記載しているとおり、線ごとの割合が `1 − 摩耗` から外れます。

`linePeeling` を 0 と 1 の間の値にすると、全体の透けと剥がれが混ざります。たとえば、`lineWear` が 0.4、`linePeeling` が 0.5 の場合は、塗膜の濃さが、剥がれていない場所で 80 %、剥がれた場所で 30 % になります。

塗膜は数 cm の大きさのまとまりで剥がれるため、塗膜が残る割合は線ごとに平均からずれます。次の表は、`mountain-no-overtaking` の 3 本の線 (幅 0.15 m、長さ 10 m) について、`linePeeling` を 1 とし、シード値を 1〜50 に変えて 1024 × 1024 で実測した値です。

| `lineWear` | 平均 | 線 1 本ごとの範囲 |
|---|---|---|
| 0.15 | 84.9 % | 82.2〜87.1 % |
| 0.4 | 60.0 % | 56.7〜62.9 % |
| 0.7 | 30.0 % | 27.8〜32.5 % |

剥がれずに残った塗膜の色は、`linePeeling` が 0 の場合と同じく、摩耗の値が大きいほど暗くなります。

#### 剥がれる場所

塗膜は、下地の高い場所と、大きさが約 8 cm と約 3 cm の 2 種類のまだらな範囲から先に剥がれます。剥がれる場所はシード値によって変わり、タイルを並べたときに V 方向の境界でつながります。

- `surface.height.source` が `noise` の場合は、輪郭の入り組んだ、数 cm の大きさのまとまりで剥がれます。
- `stones` の場合は、石の頂部から先に剥がれ、塗膜の中に石が点々と現れます。`mountain-no-overtaking-stones` で石の形に沿った剥がれを表すには、`--width 4096 --height 4096` を指定してください。1024 × 1024 では 1 ピクセルが石 1 個とほぼ同じ大きさになるため、石の形は現れず、1 ピクセル単位の細かい点になります。
- `none` の場合と、高さに使用する画像が一様な場合は、まだらな範囲だけで剥がれる場所が決まります。

タイヤ跡による凹凸の減少 (`flattening`) と轍、`puddles` のうねりは、剥がれる場所に影響しません。

剥がれる順序は、タイル全体の高さを比べて決まります。そのため、高さに使用する画像に道路の幅方向の勾配や大きな明暗があると、残る塗膜は、高い側の線で `1 − 摩耗` より少なくなり、低い側の線で多くなります。たとえば、道路の左端から右端へ約 1 mm 高くなる勾配に、標準偏差が約 0.3 mm のノイズを重ねた画像では、`lineWear` が 0.4、`linePeeling` が 1 の場合に、左の線で平均 88 %、右の線で平均 29 % の塗膜が残りました (シード値 1〜20、1024 × 1024 で実測)。

#### 下地の凹凸のならし

`paintLeveling` は、塗膜の下にある下地の凹凸を、下地全体の高さの平均に向けてならします。ならす度合いは、塗膜が残る割合に比例します。塗膜が剥がれた場所と線の外側では、下地の凹凸がそのまま残ります。`linePeeling` が 0 の場合は、摩耗した塗膜の全体が薄いものとして扱われます。たとえば、`lineWear` が 0.4、`paintLeveling` が 0.8 の場合、凹凸は 48 % (0.6 × 0.8) 小さくなります。轍とうねりはならされません。

高さが道路の幅方向に偏っている下地では、塗膜の表面が、線の周囲の下地に対して浮いたり沈んだりします。「剥がれる場所」で例に挙げた画像で `lineWear` を 0、`paintLeveling` を 1 にすると、塗膜の表面の高さの平均は、`paintLeveling` が 0 の場合と比べて、左の線で約 0.36 mm 高く、右の線で約 0.36 mm 低くなりました。

次の表は、`lineWear` を 0 に変更し、4096 × 4096 で実測した、中央線の表面での法線の傾きの平均です。

| `paintLeveling` | `mountain-no-overtaking` | `mountain-no-overtaking-stones` |
|---|---|---|
| 0 | 6.6° | 5.9° |
| 0.8 | 1.4° | 1.2° |
| 1.0 | 0° | 0° |

#### 生成時間

生成時間は、`linePeeling` を指定すると 0.3〜0.4 秒長くなり、`paintLeveling` のみの指定ではほとんど変わりません。`linePeeling` で増える時間は、線が占める面積が広いほど長くなります。`mountain-no-overtaking` の `lineWear` を 0.4 に変更し、設定例の値を追加して、4096 × 4096 で 8 回ずつ生成した実測の中央値は次のとおりです。

| 追加した項目 | 生成時間 |
|---|---|
| なし | 3.9 秒 |
| `linePeeling` のみ | 4.2 秒 |
| `paintLeveling` のみ | 3.9 秒 |
| `linePeeling` と `paintLeveling` | 4.3 秒 |

### ひび割れ

`generate` の設定で `weathering.cracks` を指定すると、亀甲状のひび割れを表せます。ひび割れは、区画線の塗膜の上にも現れます。省略した場合、ひび割れは生成されません。

```json
"weathering": {
  "cracks": { "amount": 0.5, "sizeMeters": 0.15, "widthMillimeters": 2.0, "depthMillimeters": 4.0 }
}
```

| 項目 | 既定値 | 内容 |
|---|---|---|
| `amount` | 必須 | ひび割れが現れる範囲が路面に占める割合 (0〜1)。0 ではひび割れが現れず、1 では路面全体に現れる |
| `sizeMeters` | 0.15 | ひび割れで囲まれる区画の大きさ (m、0 より大きい値) |
| `widthMillimeters` | 2.0 | ひび割れの幅 (mm、0 より大きい値)。実際の幅は場所によって変わり、おおむねこの値の 0.5〜1.5 倍になる |
| `depthMillimeters` | 4.0 | ひび割れの深さ (mm、0 以上) |

道路を横切る単独のひび割れと、補修跡は生成されません。必要な場合は、デカールとして重ねてください。

プリセット `mountain-no-overtaking-cracks` は、`mountain-no-overtaking-tire-tracks` に、`amount` を 0.5、`widthMillimeters` を 3.0 とした `cracks` を追加した設定です。

ひび割れの場所では、マップが次のように変わります。

| マップ | 変化 |
|---|---|
| Albedo | 明るさ (リニア値) が 0.2 倍になる |
| Smoothness | 変わらない |
| Normal | ひび割れの縁に、深さに応じた段差が現れる |
| AO | 0.3 倍になる |

ピクセルの一部のみがひび割れに当たる場合、変化量は、ひび割れがピクセルに占める面積の割合に比例します。

ひび割れは舗装の下から生じるものとして、ほかの劣化を重ねた後に刻まれます。そのため、`flattening` や `paintLeveling` を指定しても、ひび割れは浅くなりません。`weathering.puddles` を指定した場合は、水面より低いひび割れに水がたまり、高さは水面と同じになり、Smoothness は 0.95、AO は 1 になります。Albedo の色は、水がたまっても暗いままです。水面の高さは、ひび割れの有無で変わりません。

#### 解像度とひび割れの見え方

幅が 1 ピクセルより細いひび割れは、低い解像度ほど薄く見えます。`mountain-no-overtaking-tire-tracks` (7.95 × 10 m) を 1024 × 1024 で生成すると、1 ピクセルは約 7.8 × 9.8 mm になるため、既定の幅 (2 mm) のひび割れはほとんど見えません。ひび割れをはっきり見せるには、`--width 4096 --height 4096` を指定するか、`widthMillimeters` を 5 程度に広げてください。`amount` を 0.5 として実測した、ひび割れによる最大変化量 (0〜255 の階調) は次のとおりです。

| 解像度 | `widthMillimeters` | Albedo | Normal | AO |
|---|---|---|---|---|
| 1024 × 1024 | 2.0 | 29 | 12 | 60 |
| 1024 × 1024 | 5.0 | 86 | 28 | 150 |
| 4096 × 4096 | 2.0 | 118 | 115 | 175 |

#### ひび割れが現れる範囲

`amount` が 0.5 の場合、ひび割れのある範囲とない範囲は、平均で U 方向に約 1.2 m、V 方向に約 1.9 m ごとに入れ替わります。ひび割れは、範囲の縁に近づくほど細くなります。現れる場所と模様はシード値によって変わり、タイルを並べたときに V 方向の境界でつながります。

次の表は、`amount` 以外を既定値とし、7.95 × 10 m の道路でシード値を 1〜20 に変えて 4096 × 4096 で実測した、ひび割れそのものが路面に占める面積の割合です。

| `amount` | 平均 | シード値ごとの範囲 |
|---|---|---|
| 0.25 | 0.46 % | 0.43〜0.49 % |
| 0.5 | 1.03 % | 1.00〜1.06 % |
| 0.75 | 1.70 % | 1.67〜1.74 % |
| 1 | 2.56 % | 2.54〜2.57 % |

この割合は、`widthMillimeters` にほぼ比例し、`sizeMeters` にほぼ反比例します。`amount` を 1 として 4096 × 4096 で実測すると、`widthMillimeters` が 0.5〜8 の範囲と、`sizeMeters` が 0.075〜1.2 の範囲では、比例関係からのずれが 3 % 以内でした。1 ピクセルに複数のひび割れが入る場所では、最も近い 1 本の面積のみを計算するため、解像度が低く `sizeMeters` が小さいほど、割合が小さくなります。1024 × 1024 では、4096 × 4096 と比べて、`sizeMeters` が 0.15 の場合に約 2 %、0.04 の場合に約 7 %、0.01 の場合に約 34 % 小さくなりました。

タイルを並べると、同じひび割れ模様がタイルごとに繰り返されます。

#### 生成時間

`cracks` を指定すると、ひび割れの計算と、変化が細かくなったマップの PNG 圧縮に時間がかかるため、生成時間が長くなります。`mountain-no-overtaking-tire-tracks` に `cracks` を追加し、4096 × 4096 で 8 回ずつ生成した実測の中央値は次のとおりです。

| `amount` | 生成時間 |
|---|---|
| `cracks` を省略 | 5.0 秒 |
| 0.25 | 5.5 秒 |
| 0.5 | 5.8 秒 |
| 1 | 6.3 秒 |

## テスト

```sh
go test ./...
```

## ライセンス

Copyright (c) 2026 MitarashiDango

本ソフトウェアは [Apache License 2.0](LICENSE) のもとで提供されます。

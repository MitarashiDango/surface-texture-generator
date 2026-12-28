# Unity の Detail Maps

[下地の基本設定](surface/README.md) の例で `normal` と `detail-albedo` を生成し、道路のマテリアルに重ねます。

`detail-albedo` は、Unity の Standard シェーダーの Detail Albedo x2 に設定するマップです。乗算時の平均が 1 倍になるよう調整されるため、重ねても元のテクスチャーの明るさはほとんど変わりません。リニアカラースペースのプロジェクトで使用してください。

1. Detail Albedo x2 に `surface_detailAlbedo.png` を、Secondary Maps の Normal Map に `surface_normal.png` を設定します。
2. Secondary Maps の Tiling で、X に `roadWidthMeters / sizeMeters.u`、Y に `tileLengthMeters / sizeMeters.v` を設定します。各値は、`generate` と `generate-surface` が出力する JSON で確認できます。

たとえば、幅 7.95 m、長さ 10 m の道路に 1 m 四方の下地を重ねる場合、X は 7.95、Y は 10 です。

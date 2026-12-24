# surface-texture-generator

## これはなに？

タイル状に繰り返し並べられる路面テクスチャーを生成するコマンドラインツールです。設定 JSON を読み込み、Albedo、Normal、Metallic Smoothness、AO などのマップを PNG 形式で出力します。

道路テクスチャー向けの実行ファイル `roadtex` を提供します。

下地は手続き生成と画像 (PNG、JPEG、TGA) のどちらからでも作成できます。画像は継ぎ目が出ないように加工したうえで、実寸に合わせて並べます。下地の上には区画線 (実線、破線) と、劣化 (摩耗、退色、タイヤ跡、濡れた路面) を重ねます。区画線の摩耗は画像 (摩耗マスク) で場所ごとに変えられます。

## ビルド

Go 1.27.5 以降が必要です。次のコマンドを実行すると、`bin` ディレクトリーに実行ファイル (Windows では `roadtex.exe`) が作成されます。

```sh
go build -o bin/ ./cmd/roadtex
```

## 使い方

以下は、`bin` ディレクトリーを `PATH` に追加した場合の実行例です。

```sh
roadtex preset list
roadtex preset show mountain-no-overtaking > road.json
roadtex generate --config road.json --out-dir out
```

設定 JSON の文字コードは UTF-8 です。Windows PowerShell 5.1 の `>` は UTF-16 で書き出すため、2 行目は PowerShell 7 以降またはコマンドプロンプトで実行してください。

引数、設定 JSON、出力画像、結果 JSON の仕様は、[docs/roadtex_spec.md](docs/roadtex_spec.md) を参照してください。

## テスト

```sh
go test ./...
```

## ライセンス

MIT License

\*全文は [LICENSE](LICENSE) を参照してください。

# surface-texture-generator

## これはなに？

タイル状に繰り返し並べられる路面テクスチャーを生成するコマンドラインツールです。設定 JSON を読み込み、Albedo、Normal、Metallic Smoothness、AO などのマップを PNG 形式で出力します。

道路テクスチャー向けの実行ファイル `roadtex` を提供します。

> 開発中です。現在は、下地 (凹凸、粒、路側帯の明度差、車線の路面色) の生成と、各マップの出力までを実装しています。区画線、タイヤ跡、濡れた路面、画像の入力は未実装です。これらを使う設定を指定すると、`roadtex generate` は終了コード 1 を返します。組み込みプリセットのうち、現時点で生成できるのは `no-lane-markings` だけです。

## ビルド

Go 1.27.5 以降が必要です。次のコマンドを実行すると、`bin` ディレクトリーに実行ファイル (Windows では `roadtex.exe`) が作成されます。

```sh
go build -o bin/ ./cmd/roadtex
```

## 使い方

以下は、`bin` ディレクトリーを `PATH` に追加した場合の実行例です。

```sh
roadtex preset list
roadtex preset show no-lane-markings > road.json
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

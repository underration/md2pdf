# md2pdf

Markdown ファイルを PDF・PNG・JPEG に変換する CLI ツールです。  
[goldmark](https://github.com/yuin/goldmark) で Markdown → HTML に変換し、ヘッドレス Chrome ([chromedp](https://github.com/chromedp/chromedp)) でレンダリングして出力します。  
GitHub Flavored Markdown (GFM) と **Mermaid 図** をサポートしています。

## 機能

- **PDF** 出力（A4、余白調整済み）
- **PNG / JPEG** 出力（フルスクリーンショット）
- GitHub Flavored Markdown（テーブル・チェックボックスなど）
- Mermaid ダイアグラム（CDN 経由で自動レンダリング）
- ファイル入力 または **標準入力 (stdin)** からの読み込みに対応

## 必要条件

- Go 1.23 以上
- Google Chrome または Chromium（ヘッドレスモードで使用）

## インストール

```bash
git clone https://github.com/yourname/md2pdf.git
cd md2pdf
go build -o md2pdf .
```

## 使い方

```
md2pdf [flags]
```

| フラグ | デフォルト | 説明 |
|--------|-----------|------|
| `-i`   | stdin     | 入力 Markdown ファイルのパス |
| `-o`   | output.pdf | 出力ファイルのパス（拡張子で形式を自動判定） |
| `-f`   | （自動）  | 出力形式を強制指定: `pdf` / `png` / `jpg` |
| `-wait`| 3s        | Mermaid レンダリング待機時間 |

### 例

```bash
# Markdown ファイルを PDF に変換
md2pdf -i README.md -o output.pdf

# stdin から PDF に変換
cat README.md | md2pdf -o output.pdf

# PNG で出力
md2pdf -i README.md -o screenshot.png

# Mermaid が多い場合は待機時間を延ばす
md2pdf -i diagram.md -o diagram.pdf -wait 5s
```

## 出力形式の決定ルール

1. `-f` フラグが指定されている場合はそちらを優先
2. それ以外は `-o` で指定したファイルの拡張子から自動判定
   - `.pdf` → PDF
   - `.png` → PNG
   - `.jpg` / `.jpeg` → JPEG

## ライブラリ

| ライブラリ | 用途 |
|-----------|------|
| [yuin/goldmark](https://github.com/yuin/goldmark) | Markdown → HTML 変換（GFM 拡張付き） |
| [chromedp/chromedp](https://github.com/chromedp/chromedp) | ヘッドレス Chrome 操作・PDF/スクリーンショット生成 |
| [Mermaid.js](https://mermaid.js.org/) | ダイアグラムレンダリング（CDN 経由） |

## ライセンス

MIT
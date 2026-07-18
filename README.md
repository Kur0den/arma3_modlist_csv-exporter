# Arma 3 Modlist CSV Exporter

Arma 3のmodリストHTMLからmod名を抽出し、CSVファイルとして出力するツール

## 機能

- `list.html` から `data-type="DisplayName"` 属性を持つ要素を抽出
- インデックスとModを `output.csv` に出力

## 必要な環境

- Go 1.16以上

## インストール

```bash
git clone https://github.com/Kur0den/arma3_modlist_csv-exporter
cd arma3_modlist_csv-exporter
go mod tidy
```

## 使い方

1. **HTMLファイルを配置**
   - Arma3 Launcherからmodリストをエクスポートしてプロジェクトルートに配置
   - ファイル名を `list.html` に改名

2. **実行**
   ```bash
   go run main.go
   ```
   またはビルドしてから実行:
   ```bash
   go build -o arma3-modlist-exporter
   ./arma3-modlist-exporter
   ```

3. **出力**
   - `output.csv` が生成される
   - 形式: `Index,ModName`

## ライセンス

MIT

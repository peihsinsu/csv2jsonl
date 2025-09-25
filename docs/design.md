# CSV2JSONL 設計文件

## 專案概述
csv2jsonl 是一個命令列工具，用於將 CSV 檔案轉換為 JSON Lines (JSONL) 格式。

## 核心功能需求

### 基本轉換功能
- **CSV 讀取**: 支援標準 CSV 格式檔案讀取
- **管道輸入**: 支援從標準輸入 (stdin) 讀取 CSV 資料，實現管道操作
- **JSONL 輸出**: 將每行 CSV 資料轉換為一個 JSON 物件，輸出為 JSONL 格式
- **標題行處理**: 自動將第一行作為 JSON 物件的 key 值

### 進階功能
- **自訂分隔符**: 支援自訂 CSV 分隔符（逗號、分號、Tab 等）
- **編碼支援**: 支援多種檔案編碼格式（UTF-8, Big5, GB2312 等）
- **資料型別推斷**: 自動推斷並轉換資料型別（數字、布林值、日期等）
- **空值處理**: 處理空白欄位和 null 值
- **引號處理**: 正確處理含有引號的欄位

### 輸出選項
- **檔案輸出**: 將結果寫入指定檔案
- **標準輸出**: 直接輸出到終端機
- **壓縮輸出**: 支援 gzip 壓縮輸出
- **美化輸出**: 可選擇縮排格式化 JSON

### 效能考量
- **串流處理**: 支援大檔案的串流處理，避免記憶體溢出
- **進度顯示**: 處理大檔案時顯示進度條
- **批次處理**: 支援處理多個檔案

## 命令列介面設計

### 基本語法
```bash
# 檔案輸入
csv2jsonl [OPTIONS] <input_file> [output_file]

# 管道輸入
cat input.csv | csv2jsonl [OPTIONS] [output_file]
echo "data" | csv2jsonl [OPTIONS]
```

### 主要參數
- `-d, --delimiter <char>`: 指定 CSV 分隔符（預設: `,`）
- `-e, --encoding <encoding>`: 指定輸入檔案編碼（預設: `utf-8`）
- `-o, --output <file>`: 指定輸出檔案路徑
- `--no-header`: 不使用第一行作為標題行
- `--header <names>`: 手動指定標題行
- `--pretty`: 美化 JSON 輸出格式
- `--compress`: 使用 gzip 壓縮輸出
- `--progress`: 顯示處理進度
- `--type-inference`: 啟用自動型別推斷
- `--null-value <value>`: 指定空值的替代值
- `-h, --help`: 顯示幫助資訊
- `-V, --version`: 顯示版本資訊

### 使用範例
```bash
# 基本轉換
csv2jsonl data.csv

# 指定輸出檔案
csv2jsonl data.csv output.jsonl

# 管道輸入轉換
cat data.csv | csv2jsonl
cat data.csv | csv2jsonl -o output.jsonl

# 結合其他命令的管道操作
curl -s https://example.com/data.csv | csv2jsonl --pretty
head -n 100 large_file.csv | csv2jsonl --no-header

# 自訂分隔符和編碼
csv2jsonl -d ';' -e big5 data.csv
cat data.csv | csv2jsonl -d '\t'

# 美化輸出並壓縮
csv2jsonl --pretty --compress data.csv output.jsonl.gz
cat data.csv | csv2jsonl --pretty | gzip > output.jsonl.gz

# 處理無標題行的檔案
csv2jsonl --no-header --header "name,age,city" data.csv
echo "John,30,NYC" | csv2jsonl --no-header --header "name,age,city"

# 串接多個處理步驟
cat raw_data.csv | csv2jsonl | jq '.age > 25' | head -10
```

## 技術架構

### 實作語言選擇
- **Rust**: 高效能、記憶體安全、優秀的 CSV 處理庫
- **Python**: 開發快速、豐富的生態系統
- **Go**: 簡潔語法、優秀的併發處理

### 核心模組
1. **CLI 解析模組**: 處理命令列參數
2. **輸入模組**: 統一處理檔案輸入和標準輸入 (stdin)
3. **CSV 讀取模組**: 解析 CSV 檔案和資料流
4. **資料轉換模組**: CSV 到 JSON 的轉換邏輯
5. **型別推斷模組**: 自動推斷資料型別
6. **輸出模組**: 處理不同的輸出格式和目標

### 第三方依賴
- CSV 解析庫
- JSON 序列化庫
- 命令列參數解析庫
- 進度條顯示庫
- 壓縮處理庫

## 錯誤處理

### 錯誤類型
- **檔案不存在**: 輸入檔案路徑無效
- **權限錯誤**: 無法讀取輸入檔案或寫入輸出檔案
- **格式錯誤**: CSV 格式不正確
- **編碼錯誤**: 檔案編碼與指定編碼不符
- **記憶體不足**: 檔案過大導致記憶體不足

### 錯誤處理策略
- 提供清晰的錯誤訊息
- 支援 verbose 模式顯示詳細錯誤資訊
- 非致命性錯誤允許跳過繼續處理
- 提供錯誤復原建議

## 測試策略

### 測試案例
- 標準 CSV 檔案轉換
- 管道輸入 (stdin) 處理測試
- 含有特殊字元的資料
- 大檔案處理效能測試
- 不同編碼格式檔案
- 錯誤輸入處理
- 邊界條件測試
- 管道操作與其他工具整合測試

### 測試資料
- 小型測試檔案（< 1MB）
- 中型測試檔案（1MB - 100MB）
- 大型測試檔案（> 100MB）
- 各種編碼格式的測試檔案
- 含有特殊字元和格式的測試檔案

## 部署與發布

### 打包方式
- 編譯為單一執行檔
- 支援多平台（Windows, macOS, Linux）
- 提供安裝腳本

### 發布管道
- GitHub Releases
- 套件管理器（Homebrew, apt, yum）
- Docker 映像檔
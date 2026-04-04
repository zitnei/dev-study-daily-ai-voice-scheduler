# dev-study-daily-ai-voice-scheduler

**Go × VOICEVOX REST API** を活用した、毎日の学習・開発習慣を音声で支援するCLIスケジューラー。
外部APIとのHTTP通信・JSON永続化・ゲーミフィケーションロジックをGoで一から実装しました。

---

## 🔧 技術スタック

| 区分 | 技術・ツール |
|------|------------|
| 言語 | Go 1.21+ |
| 外部API連携 | VOICEVOX REST API（ローカルHTTPサーバー） |
| データ永続化 | JSON ファイル（`level.json`）・テキストログ（`log.txt`） |
| 音声再生 | PowerShell / afplay / aplay（OS自動判定） |
| ビルド | PyInstaller（EXE配布用） |

---

## 📐 システム設計

```
┌─────────────────────────────────────────────┐
│              adhd.go (エントリーポイント)         │
│                                             │
│  main()                                     │
│   ├── appendDailyLog()   // ログ追記           │
│   ├── showProgressGraph() // 30日グラフ出力     │
│   ├── getTimeMessage()   // 時刻別メッセージ選択  │
│   └── speakVoicevox()    // VOICEVOX API呼び出し│
│                                             │
│  経験値ループ                                  │
│   ├── addExperience()    // XP計算・レベルアップ  │
│   ├── loadLevel()        // JSON読み込み        │
│   └── saveLevel()        // JSON書き込み        │
└───────────────────┬─────────────────────────┘
                    │ HTTP POST
                    ▼
      ┌─────────────────────────┐
      │  VOICEVOX Engine        │
      │  localhost:50021        │
      │  /audio_query           │
      │  /synthesis             │
      └─────────────────────────┘
```

---

## 🌐 外部API連携の実装

VOICEVOX REST APIとの通信は **2段階のHTTP POSTリクエスト** で構成されています。

### Step 1: 音声クエリ生成（`/audio_query`）

テキストと話者IDを送り、音声合成パラメータ（JSON）を取得します。

```go
queryURL := fmt.Sprintf(
    "http://127.0.0.1:50021/audio_query?text=%s&speaker=%d",
    url.QueryEscape(text),
    speaker,
)
queryResp, err := http.Post(queryURL, "text/plain", nil)
```

### Step 2: WAVバイナリ合成（`/synthesis`）

Step 1のJSONをリクエストボディに乗せてWAVデータを受け取り、一時ファイルとして書き出します。

```go
synthURL := fmt.Sprintf("http://127.0.0.1:50021/synthesis?speaker=%d", speaker)
synthResp, err := http.Post(synthURL, "application/json", bytes.NewBuffer(queryData))
audioData, _ := io.ReadAll(synthResp.Body)
os.WriteFile(filename, audioData, 0644)
```

> **設計上のポイント:** 一時WAVファイルは再生後に `os.Remove()` で即削除し、ディスクを汚染しない設計にしています。

---

## 💾 データ永続化

### レベル・経験値（`level.json`）

```json
{
  "level": 5,
  "exp": 320,
  "next_level": 200
}
```

`json.MarshalIndent` で可読性のあるフォーマットで保存。起動のたびに読み込み・更新・書き戻しを行います。

```go
type LevelData struct {
    Level     int `json:"level"`
    Exp       int `json:"exp"`
    NextLevel int `json:"next_level"`
}
```

### 継続ログ（`log.txt`）

`os.O_APPEND | os.O_CREATE | os.O_WRONLY` フラグで毎日1行追記。ファイル不在時は自動生成されます。

---

## 🎮 ゲーミフィケーションロジック

### 経験値スケーリング

継続日数が増えるほど獲得経験値が指数的に増加する設計です。

```go
days := getDaysCount()
expBonus := exp * int(math.Pow(2, float64(days-1)))
// 例: 1日目=20XP / 5日目=320XP / 10日目=10240XP
```

### レベルアップ難易度上昇

日数に応じて必要経験値に係数を乗算し、長期継続者に適切な難易度を提供します。

```go
difficulty := 1.0 + float64(days)*0.05
required := int(math.Round(float64(data.NextLevel) * difficulty))
```

- Lv10ごとに特別音声メッセージを再生
- Lv100（`MaxLevel`）に到達すると上限固定メッセージへ分岐

---

## 🖥️ クロスプラットフォーム対応

実行環境（OS）をバイナリ検索で自動判定し、適切な音声再生コマンドを選択します。

```go
if _, err := exec.LookPath("powershell"); err == nil {
    // Windows
    cmd := exec.Command("powershell", "-c",
        fmt.Sprintf(`$p = New-Object Media.SoundPlayer "%s"; $p.PlaySync()`, filename))
} else if _, err := exec.LookPath("afplay"); err == nil {
    // macOS
    exec.Command("afplay", filename).Run()
} else {
    // Linux
    exec.Command("aplay", filename).Run()
}
```

---

## 🚀 セットアップ

### 前提条件

- Go 1.21 以上
- [VOICEVOX](https://voicevox.hiroshiba.jp/) （起動してポート50021を開いておく）

### 実行

```bash
# ソースから直接実行
go run adhd.go

# ビルドして実行
go build -o scheduler adhd.go
./scheduler
```

### Windowsスタートアップ登録（タスクスケジューラー）

1. `adhd.exe`（dist/配下）を任意の場所に配置
2. タスクスケジューラーで「基本タスクの作成」
3. トリガー：毎日 → 実行時刻を指定
4. 操作：`adhd.exe` のパスを指定

---

## 📁 ディレクトリ構成

```
dev-study-daily-ai-voice-scheduler/
├── adhd.go          # メインロジック（全機能1ファイル構成）
├── adhd.spec        # PyInstaller ビルド設定
├── dist/
│   └── adhd.exe     # Windows配布用バイナリ
├── build/           # ビルド中間生成物
├── level.json       # レベル・経験値データ（自動生成）
├── log.txt          # 継続ログ（自動生成）
└── README.md
```

---

## ⚙️ カスタマイズ

`adhd.go` 冒頭の設定セクションを変更するだけで動作を調整できます。

```go
// ======= 設定セクション =======
var FirstVoiceID = 3          // 固定キャラID（例: ずんだもん = 3）
var AllVoices = []int{1,2,...} // ランダム選出対象の全キャラ一覧
const logFile = "log.txt"     // ログファイルパス
const levelFile = "level.json"// レベルデータパス
const MaxLevel = 100          // 最大レベル上限
```

---

## 📝 技術的な工夫・意図

- **外部依存ゼロ設計** ：標準ライブラリのみで完結。`net/http` / `encoding/json` / `os/exec` を組み合わせてAPI連携・データ永続化・音声再生を全て実現
- **1ファイル完結** ：CLI補助ツールの性質上、パッケージ分割より可搬性を優先。全ロジックを `adhd.go` に集約
- **一時ファイルの確実な削除** ：音声WAVは再生直後に削除し、繰り返し実行時のファイル増加を防止
- **段階的経験値スケール** ：単純加算でなく指数増加を採用し、継続モチベーションの維持を設計に組み込み

---

## 🗓️ 今後の拡張案

- [ ] VOICEVOX接続失敗時のフォールバック（テキスト出力のみモード）
- [ ] 設定ファイル（`config.json`）の外部化
- [ ] Webダッシュボードでのログ可視化（Go HTTPサーバー追加）
- [ ] Slack / Discord Webhook通知対応

---

## ライセンス

MIT License

---

> **開発メモ:** このツールはADHD特性を持つ開発者が「毎日続けるための仕組みを自分で作る」という目的で開発しました。継続ログ・経験値・音声フィードバックはその設計思想を反映しています。

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"
)

// ======= 設定セクション =======
var FirstVoiceID = 3 // 例: ずんだもん（固定）
var AllVoices = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11} // 全キャラ一覧
const logFile = "log.txt"
const levelFile = "level.json"
const MaxLevel = 100
// ===========================

// speakVoicevox: VOICEVOXエンジンへ音声生成リクエストを送り、再生まで行う
func speakVoicevox(text string, speaker int) error {
	filename := fmt.Sprintf("voice_%d.wav", time.Now().UnixMilli())

	queryURL := fmt.Sprintf(
		"http://127.0.0.1:50021/audio_query?text=%s&speaker=%d",
		url.QueryEscape(text),
		speaker,
	)

	queryResp, err := http.Post(queryURL, "text/plain", nil)
	if err != nil {
		return fmt.Errorf("audio_query failed: %v", err)
	}
	defer queryResp.Body.Close()

	queryData, _ := io.ReadAll(queryResp.Body)

	synthURL := fmt.Sprintf("http://127.0.0.1:50021/synthesis?speaker=%d", speaker)
	synthResp, err := http.Post(synthURL, "application/json", bytes.NewBuffer(queryData))
	if err != nil {
		return fmt.Errorf("synthesis failed: %v", err)
	}
	defer synthResp.Body.Close()

	audioData, _ := io.ReadAll(synthResp.Body)

	err = os.WriteFile(filename, audioData, 0644)
	if err != nil {
		return fmt.Errorf("failed to write wav: %v", err)
	}

	if _, err := exec.LookPath("powershell"); err == nil {
		cmd := exec.Command("powershell", "-c",
			fmt.Sprintf(`$p = New-Object Media.SoundPlayer "%s"; $p.PlaySync()`, filename))
		cmd.Run()
	} else if _, err := exec.LookPath("afplay"); err == nil {
		exec.Command("afplay", filename).Run()
	} else {
		exec.Command("aplay", filename).Run()
	}

	time.Sleep(1 * time.Second)
	os.Remove(filename)
	return nil
}

// ===== 新機能追加セクション =====

type LevelData struct {
	Level     int `json:"level"`
	Exp       int `json:"exp"`
	NextLevel int `json:"next_level"`
}

func loadLevel() LevelData {
	data := LevelData{Level: 1, Exp: 0, NextLevel: 100}
	file, err := os.ReadFile(levelFile)
	if err == nil {
		json.Unmarshal(file, &data)
	}
	return data
}
func saveLevel(d LevelData) {
	b, _ := json.MarshalIndent(d, "", "  ")
	os.WriteFile(levelFile, b, 0644)
}

// 1日ごとにログ追加
func appendDailyLog() {
	now := time.Now()
	message := fmt.Sprintf("%s 今日も1歩前進しました。\n", now.Format("2006-01-02"))
	f, _ := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	defer f.Close()
	f.WriteString(message)
	fmt.Println("✅ ログ記録:", message)
}

// ログの日数カウント
func getDaysCount() int {
	data, err := os.ReadFile(logFile)
	if err != nil {
		return 1
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	return len(lines)
}

// 30日後に棒グラフ出力
func showProgressGraph() {
	data, err := os.ReadFile(logFile)
	if err != nil {
		return
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) < 30 {
		return
	}
	fmt.Println("\n📊 30日間の成長グラフ:")
	for _, line := range lines[len(lines)-30:] {
		fmt.Printf("%s %s\n", line[:10], strings.Repeat("■", rand.Intn(10)+1))
	}
	fmt.Println()
}

// 💥経験値システム（日数倍・難易度上昇・Lv100制限・特別音声あり）
func addExperience(exp int) {
	data := loadLevel()
	if data.Level >= MaxLevel {
		fmt.Println("🏆 最大レベル到達！")
		speakVoicevox("おめでとうございます。あなたは最大レベルです！", FirstVoiceID)
		return
	}

	// 📈 日数ごとに倍化（2^(日数-1)）
	days := getDaysCount()
	expBonus := exp * int(math.Pow(2, float64(days-1)))
	data.Exp += expBonus
	fmt.Printf("💫 経験値獲得: %d (x%d日ボーナス!)\n", expBonus, days)

	// 難易度上昇
	difficulty := 1.0 + float64(days)*0.05
	required := int(math.Round(float64(data.NextLevel) * difficulty))

	for data.Exp >= required && data.Level < MaxLevel {
		data.Exp -= required
		data.Level++
		data.NextLevel = int(float64(data.NextLevel) * 1.15)

		fmt.Printf("🎉 レベルアップ！ Lv.%d（次: %d）\n", data.Level, data.NextLevel)
		speakVoicevox(fmt.Sprintf("レベル%dに上がりました！", data.Level), FirstVoiceID)

		// 🎁 Lv10ごとに特別メッセージ
		if data.Level%10 == 0 {
			msg := fmt.Sprintf("すごい！レベル%d到達です！努力の成果が出ています！", data.Level)
			fmt.Println("💎 特別報酬:", msg)
			speakVoicevox(msg, FirstVoiceID)
		}

		required = int(math.Round(float64(data.NextLevel) * difficulty))
	}

	saveLevel(data)
}

// 朝・昼・夜メッセージ
func getTimeMessage() string {
	h := time.Now().Hour()
	if h >= 5 && h < 11 {
		return "おはようございます。今日は何を学びましょうか？"
	} else if h >= 11 && h < 18 {
		return "こんにちは。午後も一歩ずつ進みましょう。"
	} else {
		return "こんばんは。今日はもう十分頑張りましたね。"
	}
}

// ===== 元の構成（保持） =====

func pickRandomVoices(n int, voices []int) []int {
	if n > len(voices) {
		n = len(voices)
	}
	rand.Shuffle(len(voices), func(i, j int) { voices[i], voices[j] = voices[j], voices[i] })
	return voices[:n]
}

func main() {
	rand.Seed(time.Now().UnixNano())

	appendDailyLog()
	showProgressGraph()

	baseMessage := getTimeMessage()

	today := time.Now().Day()
	var messages []string

	commonMessages := []string{
		"今日の努力が明日の自信になります。",
		"小さな一歩が大きな成果につながります。",
		"今この瞬間に集中してみましょう。",
		"一つずつ丁寧に取り組めば大丈夫です。",
		"焦らず深呼吸してから始めましょう。",
		"今日も学びの時間を楽しみましょう。",
		"失敗も経験のうち前進している証です。",
		"落ち着いてできることから始めましょう。",
		"昨日より少しだけ成長できれば十分です。",
		"挑戦した瞬間にもう成長が始まっています。",
		"今日の自分を褒めてあげましょう。",
		"小さな積み重ねが大きな力になります。",
		"わからないことがあるのは伸びしろがある証拠です。",
		"続けるあなたはとても立派です。",
		"自分のペースでいいんです。",
		"諦めなければ必ずできるようになります。",
		"深呼吸して気持ちを整えましょう。",
		"大丈夫ゆっくりでいいですよ。",
		"少し休んでもいいあなたは頑張っています。",
		"気持ちをリセットしてもう一度トライ。",
		"完璧じゃなくていい前に進んでいることが大切です。",
		"焦らず笑顔を忘れずにいきましょう。",
		"新しい発見があなたを待っています！",
		"学ぶことがあなたを強くします。",
		"今日の自分を超えていきましょう！",
		"一歩踏み出す勇気が未来を変えます。",
		"挑戦するあなたはとても素敵です。",
		"今こそ自分の力を信じて進もう！",
		"学びを楽しむ心が成功を呼びます。",
	}

	if today%2 == 0 {
		baseMessage += "今日は開発の日です。"
		messages = append([]string{
			"集中して学びましょう。",
			"新しいことに挑戦する日です。",
			"焦らず一歩ずつ進みましょう。",
		}, commonMessages...)
	} else {
		baseMessage += "今日はPython勉強の日です。"
		messages = append([]string{
			"良いアイデアを形にしましょう。",
			"今日も一歩前進です。",
			"プログラミングを楽しみましょう。",
		}, commonMessages...)
	}

	fmt.Printf("1回目（固定）: 声ID%d → %s\n", FirstVoiceID, baseMessage)
	speakVoicevox(baseMessage, FirstVoiceID)

	time.Sleep(1500 * time.Millisecond)

	randomVoices := pickRandomVoices(5, append([]int{}, AllVoices...))
	fmt.Printf("選ばれた声ID: %v\n", randomVoices)

	for i, voice := range randomVoices {
		msg := messages[rand.Intn(len(messages))]
		fmt.Printf("%d回目: 声ID%d → %s\n", i+2, voice, msg)
		speakVoicevox(msg, voice)
		time.Sleep(1500 * time.Millisecond)
		addExperience(20)
	}

	fmt.Println("完了しました。")
}

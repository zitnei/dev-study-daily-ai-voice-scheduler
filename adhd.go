package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"time"
	"math/rand"
)

// ======= 設定セクション =======
var FirstVoiceID = 3 // 例: ずんだもん（固定）
var AllVoices = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11} // 全キャラ一覧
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

	// PowerShellで直接再生（外部プレイヤーなし）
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

// ランダムに n 個の声IDを選ぶ関数
func pickRandomVoices(n int, voices []int) []int {
	if n > len(voices) {
		n = len(voices)
	}
	rand.Shuffle(len(voices), func(i, j int) { voices[i], voices[j] = voices[j], voices[i] })
	return voices[:n]
}

func main() {
	rand.Seed(time.Now().UnixNano())

	today := time.Now().Day()
	var baseMessage string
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
		baseMessage = "おはようございます。今日はPython勉強の日です。"
		messages = append([]string{
			"集中して学びましょう。",
			"焦らず一歩ずつ進みましょう。",
			"新しいことに挑戦する日です。",
			"ステップアップのチャンスです。",
		}, commonMessages...)
	} else {
		baseMessage = "おはようございます。今日は開発の日です。"
		messages = append([]string{
			"良いアイデアを形にしましょう。",
			"今日も一歩前進です。",
			"プログラミングを楽しみましょう。",
			"集中力を大事にしましょう。",
		}, commonMessages...)
	}

	fmt.Printf("1回目（固定）: 声ID%d → %s\n", FirstVoiceID, baseMessage)
	if err := speakVoicevox(baseMessage, FirstVoiceID); err != nil {
		fmt.Println("エラー:", err)
	}

	time.Sleep(1500 * time.Millisecond)

	// --- ランダムに5つの声を選んで喋らせる ---
	randomVoices := pickRandomVoices(5, append([]int{}, AllVoices...))
	fmt.Printf("選ばれた声ID: %v\n", randomVoices)

	for i, voice := range randomVoices {
		msg := messages[rand.Intn(len(messages))]
		fmt.Printf("%d回目: 声ID%d → %s\n", i+2, voice, msg)
		if err := speakVoicevox(msg, voice); err != nil {
			fmt.Println("エラー:", err)
		}
		time.Sleep(1500 * time.Millisecond)
	}

	fmt.Println("完了しました。")
}

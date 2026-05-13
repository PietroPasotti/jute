package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	runewidth "github.com/mattn/go-runewidth"
)

const (
	reset   = "\033[0m"
	pink    = "\033[38;5;213m"
	magenta = "\033[38;5;183m"
	cyan    = "\033[38;5;159m"
	yellow  = "\033[38;5;228m"
	white   = "\033[97m"
	gray    = "\033[38;5;245m"
)

var quotes = []string{
	"Deploying charms is my love language~ ✨",
	"Have you tried `juju status`? It cures all sadness! (⌒‿⌒)",
	"Relations between services are just like friendships — they need care! 💕",
	"A well-modeled cloud is a happy cloud~ ☁️",
	"Controllers are like senpai — they watch over everything (≧◡≦)",
	"Every charm deserves love and a good README! 📖✨",
	"I heard `juju debug-log` whispers secrets if you listen carefully~ 🌸",
	"Scaling up is just making more friends! (ﾉ◕ヮ◕)ﾉ*:･ﾟ✧",
	"`juju integrate` — because no service is an island! 🏝️",
	"Bundles are just charm bouquets~ 💐",
	"Machines are temporary, charms are forever! ♡",
	"I believe in your Juju model!! (ง •̀_•́)ง",
	"Always backup your controller~ safety first! 🛡️💖",
	"Life is short, use `juju ssh` responsibly~ 🔐",
	"Your ops file is beautiful, just like you! 🎀",
	"Subordinate charms are the little helpers we all need~ (｡♥‿♥｡)",
	"`juju resolve` — even mistakes can be fixed with love! 💫",
	"Spaces and bindings: because topology matters, sweetie~ 🗺️",
	"A blocked unit is just a unit waiting for its moment~ 🌱",
	"Keep calm and `juju bootstrap`~ (＠＾◡＾)",
}

func mascotArt() []string {
	return []string{
		fmt.Sprintf("  %s(\\(\\ %s", magenta, reset),
		fmt.Sprintf("  %s( -.-)%s  %s<loves juju>%s", pink, reset, cyan, reset),
		fmt.Sprintf("  %so_(%s\"%s\"%s)%s", pink, yellow, yellow, pink, reset),
		fmt.Sprintf("  %s /|  |\\%s", gray, reset),
		fmt.Sprintf("  %s(_)  (_)%s", gray, reset),
		fmt.Sprintf("  %sjute~%s", white, reset),
	}
}

func speechBubble(quote string) []string {
	const maxWidth = 42
	words := strings.Fields(quote)
	var lines []string
	current := ""
	for _, w := range words {
		if current == "" {
			current = w
		} else if runewidth.StringWidth(current)+1+runewidth.StringWidth(w) <= maxWidth {
			current += " " + w
		} else {
			lines = append(lines, current)
			current = w
		}
	}
	if current != "" {
		lines = append(lines, current)
	}

	width := 0
	for _, l := range lines {
		if n := runewidth.StringWidth(l); n > width {
			width = n
		}
	}

	top := cyan + "╭" + strings.Repeat("─", width+2) + "╮" + reset
	bot := cyan + "╰" + strings.Repeat("─", width+2) + "╯" + reset
	tail := cyan + " ╲" + reset

	result := []string{top}
	for _, l := range lines {
		pad := strings.Repeat(" ", width-runewidth.StringWidth(l))
		result = append(result, fmt.Sprintf("%s│%s %s%s%s%s %s│%s", cyan, reset, yellow, l, reset, pad, cyan, reset))
	}
	return append(result, bot, tail)
}

func main() {
	rand.Seed(time.Now().UnixNano())
	quote := quotes[rand.Intn(len(quotes))]

	if fi, _ := os.Stdout.Stat(); (fi.Mode() & os.ModeCharDevice) == 0 {
		fmt.Println(quote)
		return
	}

	for _, l := range speechBubble(quote) {
		fmt.Println(l)
	}
	fmt.Println()
	for _, l := range mascotArt() {
		fmt.Println(l)
	}
	fmt.Println()
}

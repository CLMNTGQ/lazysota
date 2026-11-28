package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/CLMNTGQ/lazysota/internal/feeds"
	"github.com/CLMNTGQ/lazysota/internal/tui"
)

const version = "0.6.0"

func main() {
	os.Exit(run())
}

func run() int {
	language := flag.String("lang", "en", "interface language (en or fr)")
	profilePath := flag.String("profile", "", "path to a JSON profile (defaults to the built-in AI profile)")
	topics := flag.String("topics", "", "comma-separated topics for this session")
	showVersion := flag.Bool("version", false, "print the LazySOTA version")
	flag.Parse()

	if *showVersion {
		fmt.Printf("LazySOTA %s\n", version)
		return 0
	}

	locale, valid := tui.NormalizeLanguage(*language)
	if !valid {
		fmt.Fprintf(os.Stderr, "Unsupported language %q. Use en or fr.\n", *language)
		return 2
	}
	profile, err := feeds.LoadProfile(*profilePath)
	if err != nil {
		reportError(locale, "Could not load profile", "Impossible de charger le profil", err)
		return 1
	}

	if len(profile.Topics) == 0 {
		profile.Topics = feeds.ParseTopics(os.Getenv("LAZYSOTA_TOPICS"))
	}
	var overrideTopics bool
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "topics" {
			profile.Topics = feeds.ParseTopics(*topics)
			overrideTopics = true
		}
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	program := tea.NewProgram(tui.New(ctx, profile, locale, version, overrideTopics), tea.WithAltScreen(), tea.WithContext(ctx))
	if _, err := program.Run(); err != nil && ctx.Err() == nil {
		reportError(locale, "Could not start LazySOTA", "Impossible de lancer LazySOTA", err)
		return 1
	}
	return 0
}

func reportError(locale, english, french string, err error) {
	label := english
	if locale == "fr" {
		label = french
	}
	fmt.Fprintf(os.Stderr, "%s: %v\n", label, err)
}

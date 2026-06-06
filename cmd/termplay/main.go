// termplay is a terminal-native music player built on Bubble Tea and mpv.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/example/termplay/internal/config"
	"github.com/example/termplay/internal/logging"
	"github.com/example/termplay/internal/player"
	"github.com/example/termplay/internal/player/mpv"
	"github.com/example/termplay/internal/tui"
)

// version is overridden via -ldflags -X at build time.
var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "termplay: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		cfgPath string
		debug   bool
		showVer bool
		initCfg bool
		noMpv   bool
		logFile string
	)
	flag.StringVar(&cfgPath, "config", "", "path to config file (defaults to user config)")
	flag.BoolVar(&debug, "debug", false, "enable debug logging")
	flag.BoolVar(&showVer, "version", false, "print version and exit")
	flag.BoolVar(&initCfg, "init-config", false, "write a default config file and exit")
	flag.BoolVar(&noMpv, "no-mpv", false, "run without starting mpv (UI/keys only)")
	flag.StringVar(&logFile, "log-file", "", "path to log file (default: stderr)")
	flag.Parse()

	if showVer {
		fmt.Printf("termplay %s\n", version)
		return nil
	}

	if err := config.EnsureDirs(); err != nil {
		return fmt.Errorf("create dirs: %w", err)
	}
	if logFile == "" && debug {
		cache, _ := config.CacheDir()
		logFile = fmt.Sprintf("%s/termplay.log", cache)
	}
	if err := logging.Setup(debug, logFile); err != nil {
		return fmt.Errorf("setup logging: %w", err)
	}

	if initCfg {
		dst := cfgPath
		if dst == "" {
			var err error
			dst, err = config.ConfigPath()
			if err != nil {
				return err
			}
		}
		if _, err := os.Stat(dst); err == nil {
			return fmt.Errorf("config already exists at %s", dst)
		}
		if err := config.WriteExample(dst); err != nil {
			return fmt.Errorf("write config: %w", err)
		}
		fmt.Printf("wrote default config to %s\n", dst)
		return nil
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	logging.Debug("loaded config: theme=%s libraries=%d", cfg.Theme, len(cfg.Library))

	var pl player.Player
	if noMpv {
		fmt.Fprintln(os.Stderr, "termplay: --no-mpv is set, player controls will be inert")
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		pl, err = mpv.New(ctx, mpv.Config{
			Binary:    cfg.Player.MpvPath,
			ExtraArgs: cfg.Player.ExtraArgs,
			Volume:    cfg.Player.Volume,
			Debug:     debug,
		})
		cancel()
		if err != nil {
			return fmt.Errorf("start mpv: %w (try --no-mpv to test the UI without mpv)", err)
		}
		// Install a signal handler so SIGINT/SIGTERM trigger graceful
		// shutdown of the mpv child.
		sigs := make(chan os.Signal, 1)
		signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)
		go func() {
			<-sigs
			if pl != nil {
				_ = pl.Close()
			}
			os.Exit(0)
		}()
	}
	if pl != nil {
		defer pl.Close()
	}

	app := tui.New(tui.Options{Config: cfg, Player: pl})
	prog := tea.NewProgram(app, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := prog.Run(); err != nil {
		return fmt.Errorf("run tui: %w", err)
	}
	return nil
}

package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/schollz/progressbar/v3"
	"github.com/spf13/cobra"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
)

var (
	url        string
	projectId  string
	count      int
	intervalMs int
	workers    int
	logg       logger.Interface
)

func setupSignalHandler() context.Context {
	ctx, cancel := context.WithCancel(context.Background())

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		logg.Info(ctx, "Received interrupt signal")
		cancel()
	}()

	return ctx
}

func createProgressBar(count int) *progressbar.ProgressBar {
	return progressbar.NewOptions(count,
		progressbar.OptionEnableColorCodes(true),
		progressbar.OptionShowBytes(false),
		progressbar.OptionSetWidth(100),
		progressbar.OptionSetDescription("Sending requests:"),
		progressbar.OptionSetTheme(progressbar.Theme{
			Saucer:        "[cyan]#[reset]",
			SaucerHead:    "[cyan]>[reset]",
			SaucerPadding: " ",
			BarStart:      "[",
			BarEnd:        "]",
		}),
	)
}

var rootCmd = &cobra.Command{
	Use:   "Event generation",
	Short: "Generates random events",
	Run: func(cmd *cobra.Command, args []string) {
		logg = logger.NewLogger("local")
		ctx := setupSignalHandler()
		bar := createProgressBar(count)
		generator := NewEventGenerator(url, intervalMs, projectId, logg)
		generator.SetProgressBar(bar)
		err := generator.Run(ctx, count, workers)
		if err != nil {
			logg.Error(ctx, "Generator error", "err", err)
			os.Exit(1)
		}
		select {
		case <-ctx.Done():
			logg.Info(ctx, "Shutdown completed.")
		default:
			_ = bar.Finish()
			logg.Info(ctx, "All requests sent.")
		}
	},
}

func init() {
	rootCmd.Flags().StringVar(&url, "url", "http://localhost:3000/events", "url of resource")
	rootCmd.Flags().StringVar(&projectId, "projectId", "a1b2c3d4-e5f6-7890-1234-567890abcdef", "id of project related to events")
	rootCmd.Flags().IntVar(&count, "count", 100, "total count of generated events")
	rootCmd.Flags().IntVar(&intervalMs, "intervalMs", 10, "interval of event generation in ms (per worker)")
	rootCmd.Flags().IntVar(&workers, "workers", 1, "workers count")
}

func main() {
	err := rootCmd.Execute()
	if err != nil {
		logg := logger.NewLogger("local")
		logg.Error(context.Background(), "Command execution error", "err", err)
		os.Exit(1)
	}
}

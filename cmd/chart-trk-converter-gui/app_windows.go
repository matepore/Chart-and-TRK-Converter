//go:build windows

package main

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"

	"github.com/matepore/Chart-and-TRK-Converter/internal/application"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct { ctx context.Context }

func NewApp() *App { return &App{} }
func (a *App) startup(ctx context.Context) { a.ctx = ctx }

func (a *App) SelectChartFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select a Clone Hero chart",
		Filters: []runtime.FileFilter{{DisplayName: "Clone Hero chart (*.chart)", Pattern: "*.chart"}},
	})
}

func (a *App) SelectTRKFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select a Chiptune Champion track",
		Filters: []runtime.FileFilter{{DisplayName: "TRK files (*.trk)", Pattern: "*.trk"}},
	})
}

func (a *App) SelectAudioFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select song audio",
		Filters: []runtime.FileFilter{
			{DisplayName: "Audio files", Pattern: "*.ogg;*.mp3;*.wav;*.flac;*.opus;*.m4a;*.aac;*.wma"},
			{DisplayName: "All files", Pattern: "*.*"},
		},
	})
}

func (a *App) SelectChartOutput() (string, error) {
	return runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title: "Save Clone Hero chart",
		DefaultFilename: "notes.chart",
		Filters: []runtime.FileFilter{{DisplayName: "Clone Hero chart (*.chart)", Pattern: "*.chart"}},
	})
}

func (a *App) SelectOutputDirectory() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Select output directory"})
}

func (a *App) Convert(request application.Request) (application.Result, error) {
	return application.ConvertTRKToChart(request)
}

func (a *App) CustomTracksDirectory() (string, error) {
	return application.CustomTracksDirectory()
}

func (a *App) ConvertReverseToCustomTracks(request application.ReverseRequest, fileName string) (application.Result, error) {
	return application.ConvertChartToCustomTracks(request, fileName)
}

// OpenCustomTrackFolder opens the folder containing the generated TRK file in Windows Explorer.
func (a *App) OpenCustomTrackFolder(fileName string) error {
	outputPath, err := application.CustomTrackOutputPath(fileName)
	if err != nil {
		return err
	}
	folder := filepath.Dir(outputPath)
	if err := exec.Command("explorer.exe", folder).Start(); err != nil {
		return fmt.Errorf("open custom track folder %q: %w", folder, err)
	}
	return nil
}

}

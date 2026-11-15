package collector

import (
	"context"

	"github.com/activity-tracker/internal/app/platform/desktop"
)

type ScreenshotCollector struct{}

func (s *ScreenshotCollector) Collect(ctx context.Context) error {
	var desktop desktop.Desktop = &desktop.RobotgoDesktopAdapter{}
	return desktop.CaptureScreenshot()
}

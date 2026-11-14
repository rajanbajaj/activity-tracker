package collector

import (
	"context"
	"fmt"
	"image/png"
	"os"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/go-vgo/robotgo"
)

type ScreenshotCollector struct{}

func (s *ScreenshotCollector) Collect(ctx context.Context) error {
	// capture screenshot
	// Get the title of the currently focused window
	outDir := "./assets/screenshots"
	title := robotgo.GetTitle()
	prefix := strconv.FormatInt(time.Now().Unix(), 10) + "_" + uuid.NewV4().String()
	filename := outDir + "/" + prefix + "_" + strings.ToLower(title) + ".png"

	if data, err := robotgo.CaptureImg(); err != nil {
		return err
	} else {
		f, err := os.Create(filename)
		if err != nil {
			return err
		}
		defer f.Close()

		png.Encode(f, data)
		fmt.Println("capture saved:", filename)
	}
	return nil
}

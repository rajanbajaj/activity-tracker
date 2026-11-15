package desktop

import (
	"fmt"
	"image/png"
	"os"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/go-vgo/robotgo"
)

type RobotgoDesktopAdapter struct{}

func (rDesktop *RobotgoDesktopAdapter) GetActiveApp() (string, string) {
	name, bundle, _ := robotgo.GetActiveApp()
	return name, bundle
}

func (rDesktop *RobotgoDesktopAdapter) GetActiveAppTitle() string {
	return robotgo.GetTitle()
}

func (rDesktop *RobotgoDesktopAdapter) CaptureScreenshot() error {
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

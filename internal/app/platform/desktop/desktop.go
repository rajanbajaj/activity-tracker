package desktop

type Desktop interface {
	CaptureScreenshot() error
	GetActiveApp() (string, string)
	GetActiveAppTitle() string
}

package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/windows/icon.ico
var appIcon []byte

func main() {
	app := NewApp()

	// 共用 WebView2 用户数据目录（UDF）：和自研的其它 Wails 程序指向同一个
	// 目录，各程序共用同一个浏览器进程，登录态也能互通。
	udfPath, udfErr := EnsureSharedUserDataDir()
	if udfErr != nil {
		log.Printf("[ERROR] %v", udfErr)
	}

	wailsApp := application.New(application.Options{
		Name: "鼠标助手",
		Icon: appIcon,
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Services: []application.Service{
			application.NewService(app),
		},
		Windows: application.WindowsOptions{
			// 共用 UDF：%APPDATA%\MySuiteSharedWebView
			WebviewUserDataPath: udfPath,
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "鼠标助手",
		Width:            800,
		Height:           720,
		MinWidth:         700,
		MinHeight:        560,
		BackgroundColour: application.NewRGB(15, 19, 32),
		URL:              "/",
	})

	if err := wailsApp.Run(); err != nil {
		println("Error:", err.Error())
	}
}

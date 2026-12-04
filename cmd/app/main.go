// Copyright (c) 2026 ООО "Интерфейс"
// All rights reserved.

package main

import (
	"log"
	"os"
	"time"

	"gioui.org/app"
	"gioui.org/op"
	"gioui.org/unit"

	"1c-tools-go/internal/onec"
	"1c-tools-go/internal/ui"
)

// Version заполняется автоматически при сборке через -ldflags
var Version = "dev"

func main() {
	mgr, err := onec.NewManager()
	if err != nil {
		log.Fatal(err)
	}
	if err := mgr.LoadBases(); err != nil {
		log.Fatal(err)
	}

	appUI := ui.New(mgr)
	mgr.StartAutoRefresh(5 * time.Second)

	go func() {
		w := new(app.Window)
		w.Option(
			app.Title("OnecCleaner "+Version),
			app.Size(unit.Dp(860), unit.Dp(560)),
			app.MinSize(unit.Dp(860), unit.Dp(560)),
		)
		appUI.SetInvalidate(w.Invalidate)
		mgr.SetOnUpdated(w.Invalidate)

		var ops op.Ops
		for {
			switch e := w.Event().(type) {
			case app.DestroyEvent:
				os.Exit(0)
			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)
				appUI.Layout(gtx)
				e.Frame(gtx.Ops)
			}
		}
	}()
	app.Main()
}

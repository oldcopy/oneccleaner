package ui

import (
	"image"
	"image/color"
	"os/exec"
	"syscall"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

func actionButton(gtx layout.Context, th *material.Theme, btn *widget.Clickable, text string, enabled bool) layout.Dimensions {
	if !enabled {
		gtx = gtx.Disabled()
	}
	b := material.Button(th, btn, text)
	b.CornerRadius = 2
	if enabled {
		b.Background = color.NRGBA{R: 230, G: 155, B: 25, A: 255} // Тёмно-жёлтый 1С
	} else {
		b.Background = color.NRGBA{R: 180, G: 180, B: 180, A: 255}
	}
	return b.Layout(gtx)
}

func drawCard(gtx layout.Context, bg color.NRGBA, w layout.Widget) layout.Dimensions {
	return layout.Background{}.Layout(gtx,
		func(gtx layout.Context) layout.Dimensions {
			defer clip.UniformRRect(image.Rectangle{Max: gtx.Constraints.Min}, gtx.Dp(8)).Push(gtx.Ops).Pop()
			paint.Fill(gtx.Ops, bg)
			return layout.Dimensions{Size: gtx.Constraints.Min}
		},
		w,
	)
}

func drawRectBg(gtx layout.Context, bg color.NRGBA, w layout.Widget) layout.Dimensions {
	return layout.Background{}.Layout(gtx,
		func(gtx layout.Context) layout.Dimensions {
			defer clip.Rect{Max: gtx.Constraints.Min}.Push(gtx.Ops).Pop()
			paint.Fill(gtx.Ops, bg)
			return layout.Dimensions{Size: gtx.Constraints.Min}
		},
		w,
	)
}

func drawDivider(gtx layout.Context) layout.Dimensions {
	height := gtx.Dp(1)
	rect := image.Rect(0, 0, gtx.Constraints.Max.X, height)
	defer clip.Rect(rect).Push(gtx.Ops).Pop()
	paint.Fill(gtx.Ops, color.NRGBA{R: 230, G: 234, B: 240, A: 255})
	return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, height)}
}

func openFolder(path string) {
	cmd := exec.Command("cmd", "/c", "start", "/b", "explorer", path)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
	_ = cmd.Start()
}

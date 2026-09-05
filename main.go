// imgconv GUI — 基于 lxn/walk 的 Windows 原生图形界面，尽量无损转换 JPEG/PNG/JPG。
package main

import (
	"fmt"
	"image"
	"image/jpeg"
	_ "image/jpeg" // 注册 jpg 解码器
	"image/png"
	_ "image/png" // 注册 png 解码器
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
	"github.com/lxn/win"
)

var supported = map[string]bool{".png": true, ".jpg": true, ".jpeg": true}

func setStatus(lbl *walk.Label, s string) {
	if lbl != nil {
		lbl.SetText(s)
	}
}

// refreshList 把当前 files 切片重新设为 ListBox 模型（静态模型，需整体重设）。
func refreshList(files []string, lb *walk.ListBox) {
	names := make([]string, len(files))
	for i, f := range files {
		names[i] = filepath.Base(f)
	}
	lb.SetModel(names)
}

func addFiles(files *[]string, lb *walk.ListBox, paths []string) int {
	added := 0
	for _, p := range paths {
		ext := strings.ToLower(filepath.Ext(p))
		if !supported[ext] {
			continue
		}
		seen := false
		for _, e := range *files {
			if strings.EqualFold(e, p) {
				seen = true
				break
			}
		}
		if seen {
			continue
		}
		*files = append(*files, p)
		added++
	}
	if added > 0 {
		refreshList(*files, lb)
	}
	return added
}

func clearFiles(files *[]string, lb *walk.ListBox) {
	*files = (*files)[:0]
	lb.SetModel(nil)
}

func convertFile(input, dst string, quality int) error {
	st, err := os.Stat(input)
	if err != nil {
		return err
	}
	if st.IsDir() {
		return fmt.Errorf("是目录")
	}
	srcExt := strings.ToLower(filepath.Ext(input))
	isJPG := srcExt == ".jpg" || srcExt == ".jpeg"

	base := strings.TrimSuffix(input, filepath.Ext(input))
	outPath := base + "." + dst // dst ∈ {png, jpg, jpeg}

	// 已是目标 JPEG：逐字节无损复制（同名则跳过）
	if isJPG && (dst == "jpg" || dst == "jpeg") {
		if sameFile(input, outPath) {
			return nil
		}
		return copyFile(input, outPath)
	}
	// PNG->PNG 同名跳过
	if srcExt == ".png" && dst == "png" && sameFile(input, outPath) {
		return nil
	}

	in, err := os.Open(input)
	if err != nil {
		return err
	}
	defer in.Close()

	img, _, err := image.Decode(in)
	if err != nil {
		return fmt.Errorf("解码失败: %w", err)
	}

	out, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer out.Close()

	if dst == "png" {
		if err := png.Encode(out, img); err != nil {
			return fmt.Errorf("PNG 编码失败: %w", err)
		}
	} else { // jpg / jpeg —— 同为 JPEG 编码，仅扩展名不同
		if err := jpeg.Encode(out, img, &jpeg.Options{Quality: quality}); err != nil {
			return fmt.Errorf("JPEG 编码失败: %w", err)
		}
	}
	return nil
}

func sameFile(a, b string) bool {
	aa, _ := filepath.Abs(a)
	bb, _ := filepath.Abs(b)
	if strings.EqualFold(aa, bb) {
		return true
	}
	sa, ea := os.Stat(aa)
	sb, eb := os.Stat(bb)
	return ea == nil && eb == nil && os.SameFile(sa, sb)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	if si, err := in.Stat(); err == nil {
		os.Chtimes(dst, si.ModTime(), si.ModTime())
	}
	return nil
}

func itoa(n int) string { return strconv.Itoa(n) }

func main() {
	var mw *walk.MainWindow
	var listBox *walk.ListBox
	var rbPng, rbJpg, rbJpeg *walk.RadioButton
	var qualitySlider *walk.Slider
	var qualityLabel *walk.Label
	var statusLbl *walk.Label
	files := []string{}

	pickFiles := func() {
		dlg := walk.FileDialog{
			Title:  "选择图片",
			Filter: "图片 (*.png;*.jpg;*.jpeg)|*.png;*.jpg;*.jpeg|所有文件 (*.*)|*.*",
		}
		// ShowOpenMultiple：把 OFN_ALLOWMULTISELECT|OFN_EXPLORER 作为参数传入，
		// walk 才会用多选缓冲并解析 FilePaths（ShowOpen 走单文件分支，FilePaths 恒为空）。
		ok, err := dlg.ShowOpenMultiple(mw)
		if err != nil {
			setStatus(statusLbl, "对话框错误: "+err.Error())
			return
		}
		if ok {
			n := addFiles(&files, listBox, dlg.FilePaths)
			setStatus(statusLbl, "新增 "+itoa(n)+" 个，共 "+itoa(len(files))+" 个文件")
		}
	}

	doConvert := func() {
		if len(files) == 0 {
			setStatus(statusLbl, "请先添加图片文件")
			walk.MsgBox(mw, "提示", "没有可转换的文件。", walk.MsgBoxIconWarning)
			return
		}
		dst := "png"
		if rbJpg.Checked() {
			dst = "jpg"
		} else if rbJpeg.Checked() {
			dst = "jpeg"
		}
		q := qualitySlider.Value()
		okCount, failCount := 0, 0
		var lastErr string
		for _, f := range files {
			if err := convertFile(f, dst, q); err != nil {
				failCount++
				lastErr = filepath.Base(f) + ": " + err.Error()
			} else {
				okCount++
			}
		}
		msg := "成功 " + itoa(okCount) + " 个"
		if failCount > 0 {
			msg += ", 失败 " + itoa(failCount) + " 个 (" + lastErr + ")"
		}
		setStatus(statusLbl, msg)
		walk.MsgBox(mw, "imgconv", msg, walk.MsgBoxIconInformation)
	}

	updateQuality := func() {
		en := rbJpg.Checked() || rbJpeg.Checked()
		qualitySlider.SetEnabled(en)
		if en {
			qualityLabel.SetText(fmt.Sprintf("JPEG 质量: %d（越高损失越小）", qualitySlider.Value()))
		} else {
			qualityLabel.SetText("PNG 真无损 · 质量不适用")
		}
	}

	if err := (MainWindow{
		AssignTo: &mw,
		Title:    "imgconv — 无损图像转换 (PNG / JPG / JPEG)",
		MinSize:  Size{Width: 500, Height: 300},
		Font:     Font{Family: "Microsoft YaHei UI", PointSize: 9},
		OnDropFiles: func(dropped []string) {
			n := addFiles(&files, listBox, dropped)
			setStatus(statusLbl, "拖入 "+itoa(n)+" 个，共 "+itoa(len(files))+" 个文件")
		},
		Layout: VBox{},
		Children: []Widget{
			Label{Text: "支持 .png / .jpg / .jpeg · 目标 PNG 真无损 · 目标 JPG 最高质量降损"},
			Composite{
				Layout: HBox{},
				Children: []Widget{
					PushButton{Text: "＋ 添加文件", OnClicked: pickFiles},
					PushButton{Text: "清空列表", OnClicked: func() {
						clearFiles(&files, listBox)
						setStatus(statusLbl, "列表已清空")
					}},
					HSpacer{},
				},
			},
			ListBox{
				AssignTo: &listBox,
				MaxSize:  Size{Height: 240},
			},
			GroupBox{
				Title:  "目标格式",
				Layout: HBox{},
				Children: []Widget{
					RadioButton{Text: "PNG（真无损）", AssignTo: &rbPng, OnClicked: updateQuality},
					RadioButton{Text: "JPG（高质量可调）", AssignTo: &rbJpg, OnClicked: updateQuality},
					RadioButton{Text: "JPEG（同 JPG，仅扩展名不同）", AssignTo: &rbJpeg, OnClicked: updateQuality},
					HSpacer{},
				},
			},
			Composite{
				Layout: HBox{},
				Children: []Widget{
					Label{Text: "质量:"},
					Slider{
						AssignTo:      &qualitySlider,
						MinValue:      1,
						MaxValue:      100,
						Value:         100,
						StretchFactor: 1,
						OnValueChanged: func() {
							if rbJpg.Checked() {
								qualityLabel.SetText(fmt.Sprintf("%d（越高损失越小）", qualitySlider.Value()))
							}
						},
					},
					Label{
						AssignTo: &qualityLabel,
						Text:     "PNG 真无损 · 质量不适用",
					},
				},
			},
			PushButton{Text: "▶ 开始转换", OnClicked: doConvert},
			Label{AssignTo: &statusLbl, Text: "就绪 · 可拖拽图片到窗口"},
		},
	}).Create(); err != nil {
		fmt.Fprintln(os.Stderr, "创建窗口失败:", err)
		os.Exit(1)
	}

	// 窗口创建后，用 Win32 原生 MoveWindow 直接操作真实 HWND 来设大小+居中。
	// 绕开 walk 声明式布局/SetBounds 在 Run() 时被重新应用的问题。
	// GetSystemMetrics 与 MoveWindow 都用物理像素，坐标体系一致。
	const winW, winH = 500, 340
	screenW := int(win.GetSystemMetrics(win.SM_CXSCREEN))
	screenH := int(win.GetSystemMetrics(win.SM_CYSCREEN))
	x := (screenW - winW) / 2
	y := (screenH - winH) / 2
	win.MoveWindow(mw.Handle(), int32(x), int32(y), winW, winH, true)

	rbPng.SetChecked(true)
	updateQuality()

	mw.Run()
}

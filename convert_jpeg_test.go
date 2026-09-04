package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestConvertJpegPaths(t *testing.T) {
	td := "testdata"
	// 用不同基底名的副本，避免同名互相覆盖干扰断言
	jpg, _ := filepath.Abs(filepath.Join(td, "in.jpg"))
	png, _ := filepath.Abs(filepath.Join(td, "in.png"))
	copyFile(jpg, filepath.Join(td, "_j.src.jpg"))
	pngC := filepath.Join(td, "_p.src.png")
	copyFile(png, pngC)
	defer func() {
		for _, f := range []string{"_j.src.jpeg", "_j.src.jpg", "_p.src.jpeg", "_p.src.jpg", "_j.src.jpg", pngC} {
			os.Remove(f)
		}
	}()

	// 1) jpg -> jpeg：应逐字节无损复制
	if err := convertFile(filepath.Join(td, "_j.src.jpg"), "jpeg", 100); err != nil {
		t.Fatalf("jpg->jpeg: %v", err)
	}
	srcB, _ := os.ReadFile(filepath.Join(td, "_j.src.jpg"))
	dstB, err := os.ReadFile(filepath.Join(td, "_j.src.jpeg"))
	if err != nil {
		t.Fatalf("jpg->jpeg 未生成产物: %v", err)
	}
	if !bytes.Equal(srcB, dstB) {
		t.Fatalf("jpg->jpeg 应逐字节一致: src=%d dst=%d", len(srcB), len(dstB))
	}

	// 2) png -> jpeg：JPEG 编码生成产物（体积>0）
	if err := convertFile(pngC, "jpeg", 100); err != nil {
		t.Fatalf("png->jpeg: %v", err)
	}
	if st, err := os.Stat(filepath.Join(td, "_p.src.jpeg")); err != nil || st.Size() == 0 {
		t.Fatalf("png->jpeg 产物异常: %v", err)
	}

	// 3) png -> jpg 与 png -> jpeg 同为 JPEG 编码路径
	if err := convertFile(pngC, "jpg", 100); err != nil {
		t.Fatalf("png->jpg: %v", err)
	}
	if st, err := os.Stat(filepath.Join(td, "_p.src.jpg")); err != nil || st.Size() == 0 {
		t.Fatalf("png->jpg 产物异常: %v", err)
	}

	// 4) 同名同格式跳过（jpg->jpg），且源文件不被改动
	before, _ := os.Stat(filepath.Join(td, "_j.src.jpg"))
	if err := convertFile(filepath.Join(td, "_j.src.jpg"), "jpg", 100); err != nil {
		t.Fatalf("jpg->jpg 同名应跳过: %v", err)
	}
	after, _ := os.Stat(filepath.Join(td, "_j.src.jpg"))
	if before.Size() != after.Size() {
		t.Fatal("同名跳过不应改动源文件")
	}
}

package dsl

import (
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
)

// FitWindow 根据内容测量值自动调整窗口高度。
// 在窗口 Content 回调中、doc.Render() 之后调用。
// 窗口处于最大化/全屏状态时跳过调整。
func (d *Document) FitWindow(w *mygo.Window, view string) {
	if !d.NeedsAutoHeight(view) {
		return
	}
	_, h, ok := d.ContentSize(view)
	if !ok || h <= 0 {
		return
	}
	if w.IsMaximized() || w.IsFullScreen() {
		return
	}
	cw, ch := w.ContentSize()
	newH := int(h)
	if abs(newH-ch) > 1 { // 阈值 1px，避免浮点抖动
		w.SetContentSize(cw, newH)
	}
}

// FitWindowAnimated 带动画过渡的窗口高度自适应。
// duration 为动画时长，ease 为缓动函数（nil 时使用默认 ease-out）。
// 在窗口 Content 回调中、doc.Render() 之后调用。
// 动画期间会跳过测量和调整，避免反复触发。
func (d *Document) FitWindowAnimated(w *mygo.Window, view string, duration time.Duration) {
	if !d.NeedsAutoHeight(view) {
		return
	}
	// 动画进行中，跳过本次测量和调整
	d.animMu.Lock()
	animating := d.animatingViews[view]
	d.animMu.Unlock()
	if animating {
		return
	}
	_, h, ok := d.ContentSize(view)
	if !ok || h <= 0 {
		return
	}
	if w.IsMaximized() || w.IsFullScreen() {
		return
	}
	cw, ch := w.ContentSize()
	newH := int(h)
	if abs(newH-ch) <= 1 { // 阈值 1px，避免浮点抖动
		return
	}
	// 标记动画进行中
	d.animMu.Lock()
	d.animatingViews[view] = true
	// L2 修复：创建取消标记
	cancelled := new(atomic.Bool)
	d.animCancelFlags[view] = cancelled
	d.animMu.Unlock()
	// 使用 mygo 的动画系统进行平滑过渡
	animateWindowSize(w, cw, ch, cw, newH, duration, cancelled, func() {
		// 动画完成后清除标记
		d.animMu.Lock()
		delete(d.animatingViews, view)
		delete(d.animCancelFlags, view)
		d.animMu.Unlock()
	})
}

// CancelAnimations 取消指定视图的所有动画。
// L2 修复：窗口销毁时调用，防止动画协程永久卡住。
func (d *Document) CancelAnimations(view string) {
	d.animMu.Lock()
	defer d.animMu.Unlock()
	if flag, ok := d.animCancelFlags[view]; ok {
		flag.Store(true)
	}
	delete(d.animatingViews, view)
	delete(d.animCancelFlags, view)
}

// animateWindowSize 使用动画过渡窗口尺寸变化。
// 通过逐帧调用 SetContentSize 实现平滑过渡。
// L2 修复：添加取消机制，窗口销毁时停止动画。
func animateWindowSize(w *mygo.Window, fromW, fromH, toW, toH int, duration time.Duration, cancelled *atomic.Bool, onComplete func()) {
	if duration <= 0 {
		w.SetContentSize(toW, toH)
		if onComplete != nil {
			onComplete()
		}
		return
	}

	const fps = 60
	frameDuration := time.Second / fps
	totalFrames := int(duration / frameDuration)
	if totalFrames <= 0 {
		totalFrames = 1
	}

	frame := 0
	var tick func()
	tick = func() {
		// L2 修复：检查取消标记
		if cancelled != nil && cancelled.Load() {
			return
		}
		frame++
		if frame >= totalFrames {
			w.SetContentSize(toW, toH)
			if onComplete != nil {
				onComplete()
			}
			return
		}
		// ease-out quad: t * (2 - t)（修正注释：非 cubic）
		t := float64(frame) / float64(totalFrames)
		ease := t * (2 - t)
		curW := int(float64(fromW) + (float64(toW)-float64(fromW))*ease)
		curH := int(float64(fromH) + (float64(toH)-float64(fromH))*ease)
		w.SetContentSize(curW, curH)
		// 异步调度下一帧
		// P1-11 修复：在 sleep 后再次检查取消标记，避免向已销毁窗口投递 Update
		go func() {
			time.Sleep(frameDuration)
			// 再次检查取消标记
			if cancelled != nil && cancelled.Load() {
				return
			}
			w.Update(tick)
		}()
	}
	w.Update(tick)
}

// abs 返回整数的绝对值。
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

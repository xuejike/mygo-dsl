//go:build darwin && cgo

package dsl

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

// activate_window 激活窗口并提到前台。
void activate_window_cgo(void *hwnd) {
    NSWindow *window = (__bridge NSWindow *)hwnd;
    if (!window) {
        return;
    }
    [NSApp activateIgnoringOtherApps:YES];
    [window makeKeyAndOrderFront:nil];
}
*/
import "C"

import (
	"unsafe"

	"github.com/egoist/mygo"
)

// activateWindow 激活窗口并提到前台。
func activateWindow(w *mygo.Window) {
	hwnd := w.NativeHandle()
	if hwnd == 0 {
		w.Show()
		return
	}
	C.activate_window_cgo(unsafe.Pointer(hwnd))
	w.Show()
}

//go:build linux && cgo

package dsl

/*
#cgo pkg-config: x11

#include <X11/Xlib.h>
#include <stdlib.h>

// raise_window 提升窗口到前台。
// D5 修复：添加线程安全说明 - 每次调用创建独立 X Display 连接，
// 避免多线程共享连接问题。若需更高性能，应在初始化时调用 XInitThreads()
// 并复用 Display 连接。
void raise_window(unsigned long hwnd) {
    Display *dpy = XOpenDisplay(NULL);
    if (!dpy) {
        return;
    }
    
    Window w = (Window)hwnd;
    XRaiseWindow(dpy, w);
    XSetInputFocus(dpy, w, RevertToPointerRoot, CurrentTime);
    XFlush(dpy);
    XCloseDisplay(dpy);
}
*/
import "C"

import "github.com/egoist/mygo"

// activateWindow 提升窗口到前台。
func activateWindow(w *mygo.Window) {
	hwnd := w.NativeHandle()
	if hwnd == 0 {
		w.Show()
		return
	}
	C.raise_window(C.ulong(hwnd))
	w.Show()
}

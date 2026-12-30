//go:build !noebitengine

package main

import (
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego/objc"
)

// setDockIcon makes PNG data the application's Dock icon. A built
// Alice.app has it from its bundle too; this covers a bare binary. The icon
// is set on the main thread, as AppKit wants, whenever that next gets to
// it. Ebitengine must have set up the application (and loaded AppKit)
// first: see setDockIconOnce.
func setDockIcon(png []byte) {
	alloc, release := objc.RegisterName("alloc"), objc.RegisterName("release")

	data := objc.ID(objc.GetClass("NSData")).Send(alloc).
		Send(objc.RegisterName("initWithBytes:length:"), unsafe.Pointer(&png[0]), len(png))
	runtime.KeepAlive(png)
	defer data.Send(release)

	img := objc.ID(objc.GetClass("NSImage")).Send(alloc).
		Send(objc.RegisterName("initWithData:"), data)
	if img == 0 {
		return
	}
	defer img.Send(release) // the call below keeps its own reference

	objc.ID(objc.GetClass("NSApplication")).Send(objc.RegisterName("sharedApplication")).
		Send(objc.RegisterName("performSelectorOnMainThread:withObject:waitUntilDone:"),
			objc.RegisterName("setApplicationIconImage:"), img, false)
}

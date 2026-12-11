//go:build linux && cgo

package gui

/*
#cgo pkg-config: gtk+-3.0 webkit2gtk-4.1
#include <stdlib.h>
#include "native.h"
*/
import "C"

import (
	"encoding/json"
	"errors"
	"runtime"
	"sync"
	"unsafe"
)

var activeApp *App
var nativeWorkers sync.WaitGroup
var nativeSlots = make(chan struct{}, 16)

//export novacord_message
func novacord_message(view C.uintptr_t, raw *C.char) {
	message := C.GoString(raw)
	nativeWorkers.Add(1)
	go func() {
		defer nativeWorkers.Done()
		var req struct {
			ID     int    `json:"id"`
			Method string `json:"method"`
			URL    string `json:"url"`
			Body   string `json:"body"`
		}
		status, body := 400, `{"error":"Invalid native request"}`
		if len(message) <= 300*1024 && json.Unmarshal([]byte(message), &req) == nil {
			if req.Method == "EXPORT" && req.URL == "/app/export" && json.Valid([]byte(req.Body)) && len(req.Body) <= 256*1024 {
				contents := C.CString(req.Body)
				C.novacord_export(view, C.int(req.ID), contents)
				C.free(unsafe.Pointer(contents))
				return
			}
			if req.Method == "CLOSE" && req.URL == "/app/close" {
				C.novacord_close()
				status, body = 200, `{}`
			} else {
				select {
				case nativeSlots <- struct{}{}:
					status, body = activeApp.call(req.Method, req.URL, req.Body)
					<-nativeSlots
				default:
					status, body = 429, `{"error":"Too many pending requests"}`
				}
			}
		}
		payload, _ := json.Marshal(map[string]interface{}{"id": req.ID, "status": status, "body": body})
		script := C.CString("window.novacordNativeReply(" + string(payload) + ")")
		C.novacord_reply(view, script)
		C.free(unsafe.Pointer(script))
	}()
}

//export novacord_export_result
func novacord_export_result(view C.uintptr_t, id C.int, saved C.int, message *C.char) {
	status := 200
	body := map[string]interface{}{"saved": saved != 0}
	if err := C.GoString(message); err != "" {
		status = 500
		body = map[string]interface{}{"error": "Export konnte nicht gespeichert werden: " + err}
	}
	encoded, _ := json.Marshal(body)
	payload, _ := json.Marshal(map[string]interface{}{"id": int(id), "status": status, "body": string(encoded)})
	script := C.CString("window.novacordNativeReply(" + string(payload) + ")")
	C.novacord_reply(view, script)
	C.free(unsafe.Pointer(script))
}

func (a *App) Run() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	activeApp = a
	page := C.CString(a.page)
	defer C.free(unsafe.Pointer(page))
	if C.novacord_run(page) != 0 {
		return errors.New("native display unavailable")
	}
	nativeWorkers.Wait()
	activeApp = nil
	return nil
}

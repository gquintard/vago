// Package vago

package vago

/*
#cgo pkg-config: varnishapi
#cgo LDFLAGS: -lvarnishapi -lm
#include <sys/types.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <vapi/vsc.h>
#include <vapi/vsm.h>
#include <vapi/vsl.h>

int listCallback(void *priv, struct VSC_point *);
*/
import "C"

import (
	"unsafe"
)

// Semantics represents the semantics of a counter ('c', 'g', 'b', 'q', '?').
type Semantics int

const (
	SemanticsUnknown Semantics = iota
	SemanticsCounter           // 'c'
	SemanticsGauge             // 'g'
	SemanticsBitmap            // 'b'
	SemanticsBoolean           // 'q'
)

// Flags represents the display format of a counter ('i', 'B', 'b', 'q', 'd', '?').
type Flags int

const (
	FlagsUnknown  Flags = iota
	FlagsInteger        // 'i'
	FlagsBytes          // 'B'
	FlagsBitmap         // 'b'
	FlagsBoolean        // 'q'
	FlagsDuration       // 'd'
)

func semanticsFromC(c C.int) Semantics {
	switch c {
	case 'c':
		return SemanticsCounter
	case 'g':
		return SemanticsGauge
	case 'b':
		return SemanticsBitmap
	case 'q':
		return SemanticsBoolean
	default:
		return SemanticsUnknown
	}
}

func flagsFromC(c C.int) Flags {
	switch c {
	case 'i':
		return FlagsInteger
	case 'B':
		return FlagsBytes
	case 'b':
		return FlagsBitmap
	case 'q':
		return FlagsBoolean
	case 'd':
		return FlagsDuration
	default:
		return FlagsUnknown
	}
}

// Counter represents a Varnish statistic counter with metadata.
type Counter struct {
	SDesc     string    `json:"description"`
	LDesc     string    `json:"ldesc"`
	Value     uint64    `json:"value"`
	Semantics Semantics `json:"semantics"`
	Flags     Flags     `json:"flags"`
}

// Stats returns a map with all stat counters and their values.
func (v *Varnish) Stats() map[string]Counter {
	items := make(map[string]Counter)
	handle := ptrHandles.track(items)
	defer ptrHandles.untrack(handle)
	C.VSC_Iter(v.vsc, v.vsm,
		(*C.VSC_iter_f)(C.listCallback),
		handle)
	return items
}

// Stat takes a Varnish stat field and returns its value and true if found,
// 0 and false otherwise.
func (v *Varnish) Stat(s string) (uint64, bool) {
	stats := v.Stats()
	c, ok := stats[s]
	if !ok {
		return 0, false
	}
	return c.Value, true
}

// do_list_cb()
//
//export listCallback
func listCallback(handle unsafe.Pointer, pt *C.struct_VSC_point) C.int {
	priv := ptrHandles.get(handle)
	if pt == nil || priv == nil {
		return 1
	}
	name := C.GoString(pt.name)
	items, ok := priv.(map[string]Counter)
	if !ok {
		return 1
	}
	items[name] = Counter{
		SDesc:     C.GoString(pt.sdesc),
		LDesc:     C.GoString(pt.ldesc),
		Value:     *(*uint64)(unsafe.Pointer(pt.ptr)),
		Semantics: semanticsFromC(pt.semantics),
		Flags:     flagsFromC(pt.format),
	}
	return 0
}

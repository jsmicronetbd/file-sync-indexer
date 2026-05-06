package config

import "os"

const FLAG_CLIENTS_IMPORT = "ENABLE_CLIENTS_IMPORT"
const FLAG_INTAKES_IMPORT = "ENABLE_INTAKES_IMPORT"
const FLAG_MATTERS_IMPORT = "ENABLE_MATTERS_IMPORT"
const FLAG_STRUCTS_IMPORT = "ENABLE_STRUCTS_IMPORT"
const FLAG_FILES_IMPORT = "ENABLE_FILES_IMPORT"

const FLAG_CLIENTS_POLLER = "ENABLE_CLIENTS_POLLER"
const FLAG_INTAKES_POLLER = "ENABLE_INTAKES_POLLER"
const FLAG_FOLDERS_POLLER = "ENABLE_FOLDERS_POLLER"
const FLAG_STRUCTS_POLLER = "ENABLE_STRUCTS_POLLER"
const FLAG_FILES_POLLER = "ENABLE_FILES_POLLER"
const FLAG_INTAKE_FILES_POLLER = "ENABLE_INTAKE_FILES_POLLER"

const FLAG_DEBUG_POLLER = "DEBUG_POLLER"

var defaultFlags = []string{
	FLAG_CLIENTS_IMPORT,
	FLAG_INTAKES_IMPORT,
	FLAG_MATTERS_IMPORT,
	FLAG_STRUCTS_IMPORT,
	FLAG_FILES_IMPORT,

	FLAG_CLIENTS_POLLER,
	FLAG_INTAKES_POLLER,
	FLAG_FOLDERS_POLLER,
	FLAG_STRUCTS_POLLER,
	FLAG_FILES_POLLER,
	FLAG_INTAKE_FILES_POLLER,

	FLAG_DEBUG_POLLER,
}

type Flags struct {
	set map[string]struct{}
}

func NewFlags() *Flags {
	return &Flags{
		set: make(map[string]struct{}),
	}
}

func GetFlagsFromEnv() *Flags {
	f := NewFlags()
	for _, flag := range defaultFlags {
		if os.Getenv(flag) != "" {
			f.Enable(flag)
		}
	}
	return f
}

func (f *Flags) Disable(key string) {
	delete(f.set, key)
}

func (f *Flags) Enable(key string) {
	f.set[key] = struct{}{}
}

func (f *Flags) IsEnabled(key string) bool {
	_, ok := f.set[key]
	return ok
}

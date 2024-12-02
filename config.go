package portaudio

/*
// PA_LITTLE_ENDIAN ? PTHREAD_CANCELED ?
// HAVE_MACH_ABSOLUTE_TIME ?
// PA_USE_C99_LRINTF looks still experimental
// for debug: PA_ENABLE_DEBUG_OUTPUT PA_LOG_API_CALLS

// #cgo CFLAGS: -Iportaudio/include -Iportaudio/src/common
// #cgo CXXFLAGS: -Iportaudio/include -Iportaudio/src/common
#cgo !windows CFLAGS: -Iportaudio/src/os/unix
#cgo !windows CXXFLAGS: -Iportaudio/src/os/unix
#cgo windows CFLAGS: -Iportaudio/src/os/win
#cgo windows CXXFLAGS: -Iportaudio/src/os/win
// #cgo asio CFLAGS: -Iportaudio/src/hostapi/asio -Iasio_sdk/src/hostapi/asio
// #cgo asio CXXFLAGS: -Iportaudio/src/hostapi/asio

#cgo LDFLAGS: -lm
#cgo linux LDFLAGS: -ldl

#cgo linux CFLAGS: -DCGO_UNIX -DPA_USE_ALSA -DPA_ALSA_DYNAMIC -DHAVE_NANOSLEEP -DHAVE_CLOCK_GETTIME -DPTHREAD_CANCEL
#cgo linux CXXFLAGS: -DCGO_UNIX -DPA_USE_ALSA -DPA_ALSA_DYNAMIC -DHAVE_NANOSLEEP -DHAVE_CLOCK_GETTIME -DPTHREAD_CANCEL
#cgo linux LDFLAGS: -lasound

#cgo darwin CFLAGS: -DCGO_UNIX -DPA_USE_COREAUDIO
#cgo darwin CXXFLAGS: -DCGO_UNIX -DPA_USE_COREAUDIO
#cgo darwin LDFLAGS: -framework CoreFoundation -framework CoreServices -framework CoreAudio -framework AudioToolBox -framework AudioUnit

#cgo windows CFLAGS: -DCGO_WINDOWS -DPA_USE_WMME -DPA_USE_WASAPI
#cgo windows CXXFLAGS: -DCGO_WINDOWS -DPA_USE_WMME -DPA_USE_WASAPI
#cgo ASIO CFLAGS: -DPA_USE_ASIO
#cgo ASIO CXXFLAGS: -DPA_USE_ASIO
#cgo windows LDFLAGS: -lwinmm -lole32 -luuid
*/
import "C"

//go:generate go run ./gen/main.go

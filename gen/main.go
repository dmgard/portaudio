package main

import (
	"flag"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
)

var asioDir = flag.String("asio", "", "Directory containing the Steinberg ASIO SDK")
var paDir = flag.String("pa", "", "alternate directory to source portaudio files")

func main() {
	base, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	PaDir := filepath.Join(base, "/portaudio")
	if *paDir != "" {
		PaDir = *paDir
	}
	info, err := os.Stat(PaDir)
	if err != nil || !info.IsDir() {
		if err != nil {
			log.Println(err)
		}
		log.Println("no/invalid portaudio directory found or provided")
		os.Exit(1)
	}
	
	AsioDir := filepath.Join(base, "/asiosdk")
	if *asioDir != "" {
		AsioDir = *asioDir
	}
	info, err = os.Stat(AsioDir)
	if err != nil || !info.IsDir() {
		AsioDir = ""
		if err != nil {
			log.Println(err)
		}
		log.Println("no asio sdk found or requested")
	}
	
	var failed int
	
	// TODO clear all before copying?
	
	// common/shared
	failed += flattenDir(filepath.Join(PaDir, "/include"), "include", "")
	failed += flattenDir(filepath.Join(PaDir, "/src/common"), "common", "")
	failed += flattenDir(filepath.Join(PaDir, "/src/hostapi/jack"), "common jack", "PA_USE_JACK")
	failed += flattenDir(filepath.Join(PaDir, "/src/hostapi/skeleton"), "common skeleton", "PA_USE_SKELETON")
	
	// unix, unixlikes
	failed += flattenDir(filepath.Join(PaDir, "/src/os/unix"), "unix", "CGO_UNIX")
	// SGI?
	failed += flattenDir(filepath.Join(PaDir, "/src/hostapi/asihpi"), "asihpi", "PA_USE_ASIHPI")
	failed += flattenDir(filepath.Join(PaDir, "/src/hostapi/coreaudio"), "coreaudio", "PA_USE_COREAUDIO")
	failed += flattenDir(filepath.Join(PaDir, "/src/hostapi/pulseaudio"), "pulseaudio", "PA_USE_PULSE")
	
	// linux
	failed += flattenDir(filepath.Join(PaDir, "/src/hostapi/alsa"), "linux alsa", "PA_USE_ALSA")
	failed += flattenDir(filepath.Join(PaDir, "/src/hostapi/sndio"), "linux sndio", "PA_USE_SNDIO")
	failed += flattenDir(filepath.Join(PaDir, "/src/hostapi/OSS"), "linux OSS", "PA_USE_OSS")
	
	// windows
	failed += flattenDir(filepath.Join(PaDir, "/src/os/win"), "windows", "CGO_WINDOWS")
	failed += flattenDir(filepath.Join(PaDir, "/src/hostapi/wasapi"), "windows wasapi", "PA_USE_WASAPI")
	failed += flattenDir(filepath.Join(PaDir, "/src/hostapi/wmme"), "windows mme", "PA_USE_WMME")
	failed += flattenDir(filepath.Join(PaDir, "/src/hostapi/dsound"), "windows direct sound", "PA_USE_DS")
	failed += flattenDir(filepath.Join(PaDir, "/src/hostapi/wdmks"), "windows kernel streaming", "PA_USE_WDMKS")
	failed += flattenDir(filepath.Join(PaDir, "/src/hostapi/asio"), "asio", "PA_USE_ASIO")
	
	if AsioDir != "" {
		failed += flattenDir(filepath.Join(AsioDir, "/common"), "asio common", "PA_USE_ASIO")
		failed += flattenDir(filepath.Join(AsioDir, "/host"), "asio host", "PA_USE_ASIO")
		failed += flattenDir(filepath.Join(AsioDir, "/host/pc"), "asio host/pc", "PA_USE_ASIO")
		
		os.Remove("dllentry.cpp")
		os.Remove("asiodrvr.cpp")
		os.Remove("asiodrvr.h")
		
		// TODO add steinberg sdk files to .gitignore?
	}
	
	if failed > 0 {
		os.Exit(1)
	}
}

func flattenDir(baseDir string, context string, buildflag string) (failed int) {
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		log.Println(err)
		failed++
		return
	}
	
	for _, file := range entries {
		if !IsCorCpp(file.Name()) {
			continue
		}
		
		target, err := os.Create(file.Name())
		if err != nil {
			log.Printf("%s file create error: %v", context, err)
			failed++
			continue
		}
		defer target.Close()
		
		source, err := os.Open(filepath.Join(baseDir, file.Name()))
		if err != nil {
			log.Printf("%s file open error: %v", context, err)
			failed++
			continue
		}
		defer source.Close()
		
		if buildflag != "" {
			if _, err = target.Write([]byte("#ifdef " + buildflag + "\n")); err != nil {
				log.Printf("%s buildflag header write error: %v", context, err)
				failed++
				continue
			}
		}
		
		if _, err = io.Copy(target, source); err != nil {
			log.Printf("%s file copy error: %v", context, err)
			failed++
			continue
		}
		
		if buildflag != "" {
			if _, err = target.Write([]byte("\n#endif // " + buildflag)); err != nil {
				log.Printf("%s buildflag tail write error: %v", context, err)
				failed++
				continue
			}
		}
	}
	return failed
}

func IsCorCpp(name string) bool {
	return strings.HasSuffix(name, ".cpp") ||
		strings.HasSuffix(name, ".c") ||
		strings.HasSuffix(name, ".h")
}


func clearFromDir(baseDir string, context string, buildflag string) (failed int) {
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		log.Println(err)
		failed++
		return
	}
	
	for _, file := range entries {
		if !IsCorCpp(file.Name()) {
			continue
		}
		
		if err := os.Remove(file.Name()); err != nil {
			log.Println(err)
		}
	}
	return failed
}

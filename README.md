# portaudio statically linked for Go

Portaudio from http://files.portaudio.com/download.html (MIT-compatible licensed)

Go bindings from https://github.com/gordonklaus/portaudio (MIT licensed)

[Inspired by](https://github.com/KarpelesLab/static-portaudio/portaudio)

To get CGO to statically compile some of the CPP files needed for some platform-API combinations and to work around limitations of CGO-as-a-build-system, a workaround is used: dump all source C/CPP files into the root directory and use conditonal preprocessor directives to select OS/headers instead of includes.
Run `go generate` in this directory to copy and pragma-guard the required files.

# ASIO
The Steinberg ASIO license prohibits redistribution of their ASIO SDK source files, though the files are freely and openly available for use. If you want ASIO, you'll have to
- Unzip the contents of your copy of the ASIO sdk to `./asiosdk`
- Run go generate (directive included in `./config.go`, must have package root as the working directory) to extract the required files
- Build with the -ASIO build tag

# TODO
- Can probably just generate c/cpp files that import desired files, at least in some cases
- Could pull down portaudio source and asio sdk via go generate
  - ~~Keep in temp directory, remove after?~~
    - os/win at least needs to be included via CFLAGS _and_ copied to the root, perhaps for ASIO alone.
    - mingw header files in ./portaudio/src/hostapi/wasapi/mingw-include are referenced by relative path from ./portaudio/src/os/win, so they can't be flattened with everything else
- Test cross-compile
- Stub files to pass CFLAGS enabling different host apis based on Go build tags
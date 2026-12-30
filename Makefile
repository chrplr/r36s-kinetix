# R36S (ArkOS, 64-bit ARM) build. go-sdl3 needs no C compiler and embeds SDL,
# so this cross-compiles from any machine with Go.

PORTS := dist/ports

.PHONY: all build package install test clean

all: package

# Always run: go decides what is out of date, including in replaced modules.
build:
	mkdir -p $(PORTS)/kinetix
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o $(PORTS)/kinetix/kinetix .

# Unzip the result into the card's ports/ folder.
package: build
	install -m 755 Kinetix.sh $(PORTS)/Kinetix.sh
	cp LICENSE LICENSES-third-party README.md $(PORTS)/kinetix/
	rm -f dist/kinetix-r36s.zip
	cd $(PORTS) && zip -qr ../kinetix-r36s.zip Kinetix.sh kinetix

# make install EASYROMS=/media/you/EASYROMS
install: package
	@test -n "$(EASYROMS)" || { echo "usage: make install EASYROMS=/path/to/EASYROMS" >&2; exit 1; }
	@test -d "$(EASYROMS)/ports" || { echo "no ports folder in $(EASYROMS): is the card mounted?" >&2; exit 1; }
	mkdir -p "$(EASYROMS)/ports/kinetix"
	cp $(PORTS)/Kinetix.sh "$(EASYROMS)/ports/"
	cp $(PORTS)/kinetix/* "$(EASYROMS)/ports/kinetix/"
	sync

test:
	SDL_VIDEO_DRIVER=offscreen SDL_RENDER_DRIVER=opengles2 SDL_AUDIO_DRIVER=dummy go test -count=1 -v .

clean:
	rm -rf dist

package assets

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	_ "image/png" // Register the PNG decoder so image.Decode can read the tile assets.
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

//go:embed images/*.png fonts/*.ttf
var assetsFS embed.FS

type Fonts struct {
	Regular *text.GoTextFaceSource
	Bold    *text.GoTextFaceSource
}

func LoadFonts() (*Fonts, error) {
	regular, err := loadFontFile("MPLUSRounded1c-Regular.ttf")
	if err != nil {
		return nil, err
	}
	bold, err := loadFontFile("MPLUSRounded1c-Bold.ttf")
	if err != nil {
		return nil, err
	}
	return &Fonts{Regular: regular, Bold: bold}, nil
}

func loadFontFile(name string) (*text.GoTextFaceSource, error) {
	data, err := assetsFS.ReadFile("fonts/" + name)
	if err != nil {
		return nil, fmt.Errorf("load font %s: %w", name, err)
	}
	source, err := text.NewGoTextFaceSource(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode font %s: %w", name, err)
	}
	return source, nil
}

type Atlas struct {
	img map[string]*ebiten.Image
}

func LoadAtlas() (*Atlas, error) {
	entries, err := assetsFS.ReadDir("images")
	if err != nil {
		return nil, err
	}
	m := map[string]*ebiten.Image{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".png") {
			continue
		}
		b, err := assetsFS.ReadFile("images/" + e.Name())
		if err != nil {
			return nil, fmt.Errorf("missing asset %s: %w", e.Name(), err)
		}
		img, _, err := image.Decode(bytes.NewReader(b))
		if err != nil {
			return nil, fmt.Errorf("decode %s: %w", e.Name(), err)
		}
		m[e.Name()] = ebiten.NewImageFromImage(img)
	}
	return &Atlas{img: m}, nil
}

func (a *Atlas) Get(name string) *ebiten.Image {
	im := a.img[name]
	if im == nil {
		im = a.img["blue@2x.png"]
	}
	return im
}

var tileToName = [...]string{
	"", "blue@2x.png", "green@2x.png", "purple@2x.png",
	"red@2x.png", "white@2x.png", "yellow@2x.png",
}

func ImageName(tile int) string {
	if tile <= 0 || tile >= len(tileToName) {
		return tileToName[1]
	}
	return tileToName[tile]
}

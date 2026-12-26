package imagens

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"strings"
	"testing"

	"konkilojaslocais/backend/internal/regras"
)

const umaLoja = "01900000-0000-7000-8000-0000000000a1"

var vermelho = color.RGBA{220, 20, 20, 255}

// foto tem o quarto superior esquerdo vermelho e o resto azul.
func foto(l, a int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, l, a))
	for y := range a {
		for x := range l {
			if x < l/2 && y < a/2 {
				img.SetRGBA(x, y, vermelho)
			} else {
				img.SetRGBA(x, y, color.RGBA{20, 20, 220, 255})
			}
		}
	}
	return img
}

func emJPEG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// comExif põe a orientação e um texto, como o celular faz com a localização.
func comExif(j []byte, ordem binary.AppendByteOrder, orientacao uint16) []byte {
	t := []byte("II")
	if ordem.String() == "BigEndian" {
		t = []byte("MM")
	}
	t = ordem.AppendUint16(t, 42)
	t = ordem.AppendUint32(t, 8)
	t = ordem.AppendUint16(t, 1)
	t = ordem.AppendUint16(t, 0x0112)
	t = ordem.AppendUint16(t, 3)
	t = ordem.AppendUint32(t, 1)
	t = ordem.AppendUint16(t, orientacao)
	t = append(t, "\x00\x00GPS-SECRETO"...)
	corpo := append([]byte("Exif\x00\x00"), t...)
	s := binary.BigEndian.AppendUint16([]byte{0xFF, 0xD8, 0xFF, 0xE1}, uint16(len(corpo)+2))
	return append(append(s, corpo...), j[2:]...)
}

func abrir(t *testing.T, b []byte) image.Image {
	t.Helper()
	img, formato, err := image.Decode(bytes.NewReader(b))
	if err != nil || formato != "jpeg" {
		t.Fatalf("saída em %q: %v", formato, err)
	}
	return img
}

func TestPrepararReduzSemAmpliar(t *testing.T) {
	v, err := preparar(bytes.NewReader(emJPEG(t, foto(2000, 1000))), Foto)
	if err != nil {
		t.Fatal(err)
	}
	for lado, quer := range map[int]image.Point{400: {400, 200}, 900: {900, 450}, 1600: {1600, 800}} {
		if m := abrir(t, v[lado]).Bounds().Size(); m != quer {
			t.Errorf("%d = %v, esperado %v", lado, m, quer)
		}
	}
	v, _ = preparar(bytes.NewReader(emJPEG(t, foto(100, 60))), Foto)
	if m := abrir(t, v[1600]).Bounds().Size(); m != (image.Point{X: 100, Y: 60}) {
		t.Errorf("a imagem pequena foi ampliada para %v", m)
	}
}

func TestPrepararGiraEApagaALocalizacao(t *testing.T) {
	// Onde fica o quarto vermelho depois de girar: esquerda e em cima?
	for orientacao, quer := range map[uint16][2]bool{
		1: {true, true}, 2: {false, true}, 3: {false, false}, 4: {true, false},
		5: {true, true}, 6: {false, true}, 7: {false, false}, 8: {true, false},
		99: {true, true},
	} {
		for _, ordem := range []binary.AppendByteOrder{binary.LittleEndian, binary.BigEndian} {
			v, err := preparar(bytes.NewReader(comExif(emJPEG(t, foto(200, 100)), ordem, orientacao)), Logo)
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(v[400], []byte("SECRETO")) || bytes.Contains(v[400], []byte("Exif")) {
				t.Error("os dados escondidos na foto continuam")
			}
			img := abrir(t, v[400])
			l, a := img.Bounds().Dx(), img.Bounds().Dy()
			if deitada := orientacao < 5 || orientacao == 99; deitada != (l == 200 && a == 100) {
				t.Errorf("orientação %d: %dx%d", orientacao, l, a)
			}
			x, y := l*3/4, a*3/4
			if quer[0] {
				x = l / 4
			}
			if quer[1] {
				y = a / 4
			}
			if r, _, b, _ := img.At(x, y).RGBA(); r < b {
				t.Errorf("orientação %d: o canto vermelho não está onde devia", orientacao)
			}
		}
	}
}

func TestTransparenteViraBranco(t *testing.T) {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, 20, 20))); err != nil {
		t.Fatal(err)
	}
	v, err := preparar(&b, Logo)
	if err != nil {
		t.Fatal(err)
	}
	if r, _, _, _ := abrir(t, v[400]).At(10, 10).RGBA(); r>>8 < 250 {
		t.Errorf("fundo = %d, esperado branco", r>>8)
	}
}

func TestPrepararRecusa(t *testing.T) {
	bom := emJPEG(t, foto(50, 50))
	enorme := append([]byte{}, bom...)
	i := bytes.Index(enorme, []byte{0xFF, 0xC0}) // onde o JPEG diz as medidas
	binary.BigEndian.PutUint16(enorme[i+5:], 60000)
	binary.BigEndian.PutUint16(enorme[i+7:], 60000)
	for nome, b := range map[string][]byte{
		"vazio": nil, "texto": []byte("oi"), "svg": []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`),
		"gif": []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"), "cortada": bom[:len(bom)/3],
		"pesada": append(bytes.Clone(bom), make([]byte, TamanhoMaximo)...), "pixels demais": enorme,
	} {
		var r regras.Recusa
		if _, err := preparar(bytes.NewReader(b), Logo); !errors.As(err, &r) {
			t.Errorf("%s: %v, esperada uma recusa", nome, err)
		}
	}
}

// Um arquivo malformado não pode derrubar a API.
func FuzzOrientacao(f *testing.F) {
	f.Add([]byte("\xFF\xD8\xFF\xE1\x00\x10Exif\x00\x00II*\x00\x08\x00\x00\x00"))
	f.Add([]byte("\xFF\xD8\xFF\xE1\x00\x10Exif\x00\x00MM\x00*\xFF\xFF\xFF\xFF"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if o := orientacaoExif(b); o < 1 || o > 8 {
			t.Errorf("orientação %d", o)
		}
	})
}

type memoria struct {
	arquivos map[string][]byte
	falhaEm  string
}

func (m *memoria) Guardar(_ context.Context, chave string, b []byte) error {
	if m.falhaEm != "" && strings.HasSuffix(chave, m.falhaEm) {
		return errors.New("disco cheio")
	}
	m.arquivos[chave] = b
	return nil
}

func (m *memoria) Abrir(_ context.Context, chave string) (io.ReadCloser, error) {
	b, ok := m.arquivos[chave]
	if !ok {
		return nil, regras.ErrNaoEncontrado
	}
	return io.NopCloser(bytes.NewReader(b)), nil
}

func (m *memoria) Apagar(_ context.Context, chave string) error {
	delete(m.arquivos, chave)
	return nil
}

func TestFalhaNoMeioNaoDeixaSobras(t *testing.T) {
	m := &memoria{map[string][]byte{}, "/900.jpg"}
	if _, err := Novas(m).Guardar(t.Context(), umaLoja, bytes.NewReader(emJPEG(t, foto(50, 50))), Foto); err != ErrIndisponivel {
		t.Errorf("erro = %v", err)
	}
	if len(m.arquivos) != 0 {
		t.Errorf("sobraram %d arquivos", len(m.arquivos))
	}
}

func TestAbrirSoOQueGravamos(t *testing.T) {
	m := &memoria{map[string][]byte{"segredo.jpg": {1}, "lojas/../segredo.jpg": {1}}, ""}
	i := Novas(m)
	chave, err := i.Guardar(t.Context(), umaLoja, bytes.NewReader(emJPEG(t, foto(50, 50))), Logo)
	if err != nil {
		t.Fatal(err)
	}
	if r, err := i.Abrir(t.Context(), chave+"/400.jpg"); err != nil || r == nil {
		t.Errorf("Abrir = %v", err)
	}
	for _, c := range []string{"", "segredo.jpg", "lojas/../segredo.jpg", chave, chave + "/401.jpg", chave + "/900.jpg", chave + "/400.jpg\n"} {
		if _, err := i.Abrir(t.Context(), c); err != regras.ErrNaoEncontrado {
			t.Errorf("Abrir(%q) = %v", c, err)
		}
	}
}

func TestS3(t *testing.T) {
	if _, err := NovoS3("rustfs:9000", "a", "b", "c"); err == nil {
		t.Error("aceitou um endereço sem http")
	}
	endereco := os.Getenv("S3_URL")
	if endereco == "" {
		t.Skip("S3_URL não definida")
	}
	s, err := NovoS3(endereco, os.Getenv("S3_ACCESS_KEY"), os.Getenv("S3_SECRET_KEY"), "teste-"+strings.ToLower(t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	const chave = "lojas/x/1.jpg"
	if _, err := s.Abrir(ctx, chave); err != regras.ErrNaoEncontrado {
		t.Errorf("antes de existir = %v", err)
	}
	if err := s.Guardar(ctx, chave, []byte("conteúdo")); err != nil {
		t.Fatal(err)
	}
	r, err := s.Abrir(ctx, chave)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := io.ReadAll(r); err != nil || string(b) != "conteúdo" {
		t.Errorf("lido %q, %v", b, err)
	}
	_ = r.Close()
	if err := s.Apagar(ctx, chave); err != nil {
		t.Error(err)
	}
	if _, err := s.Abrir(ctx, chave); err != regras.ErrNaoEncontrado {
		t.Errorf("depois de apagar = %v", err)
	}
	if err := s.cliente.RemoveBucket(ctx, s.balde); err != nil {
		t.Error(err)
	}
}

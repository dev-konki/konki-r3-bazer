// Package backup copia e restaura os bancos e as imagens.
//
// Cada cópia é uma pasta com um arquivo por banco, um com as imagens e o resumo.json, com as somas de conferência.
// Os segredos do servidor (.env e .env.zitadel) não entram: sem eles, os dados do Zitadel não abrem.
package backup

import (
	"archive/tar"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"konkilojaslocais/backend/internal/regras"
)

const (
	formato       = "20060102T150405Z"
	parcial       = ".parcial"
	arquivoResumo = "resumo.json"
	arquivoImgs   = "imagens.tar"

	// A política de privacidade promete no máximo 30 dias. A limpeza só roda junto da cópia do dia, daí a folga.
	guarda = 29 * 24 * time.Hour
)

type Armazem interface {
	Listar(ctx context.Context, fn func(chave string) error) error
	// Abrir devolve regras.ErrNaoEncontrado se não houver o arquivo.
	Abrir(ctx context.Context, chave string) (io.ReadCloser, error)
	Guardar(ctx context.Context, chave string, conteudo []byte) error
}

type Backup struct {
	Pasta    string
	Bancos   []string // os nomes no PostgreSQL
	Postgres *Postgres
	Armazem  Armazem
}

// Resumo é gravado por último, com a soma SHA-256 de cada arquivo.
type Resumo struct {
	Quando   time.Time         `json:"quando"`
	Bancos   []string          `json:"bancos"`
	Imagens  int               `json:"imagens"`
	Arquivos map[string]string `json:"arquivos"`
}

func arquivoDo(banco string) string { return banco + ".dump" }

// Criar faz uma cópia nova e só então apaga as vencidas. Uma falha não deixa cópia pela metade nem apaga as antigas.
func (b *Backup) Criar(ctx context.Context) (pasta string, r Resumo, err error) {
	agora := time.Now().UTC()
	pasta = filepath.Join(b.Pasta, agora.Format(formato))
	r = Resumo{Quando: agora, Bancos: b.Bancos, Arquivos: map[string]string{}}
	// Só o dono lê: a cópia traz todos os dados pessoais.
	if err := os.MkdirAll(b.Pasta, 0o700); err != nil {
		return "", r, err
	}
	tmp := pasta + parcial
	if err := os.Mkdir(tmp, 0o700); err != nil {
		return "", r, err
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(tmp)
		}
	}()
	// As imagens vêm depois dos bancos, para nenhuma citada neles faltar.
	for _, banco := range b.Bancos {
		if err := gravar(tmp, arquivoDo(banco), r, func(w io.Writer) error { return b.Postgres.copiar(ctx, banco, w) }); err != nil {
			return "", r, fmt.Errorf("copiar o banco %s: %w", banco, err)
		}
	}
	if err := gravar(tmp, arquivoImgs, r, func(w io.Writer) (err error) { r.Imagens, err = b.copiarImagens(ctx, w); return err }); err != nil {
		return "", r, fmt.Errorf("copiar as imagens: %w", err)
	}
	texto, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", r, err
	}
	if err := os.WriteFile(filepath.Join(tmp, arquivoResumo), texto, 0o600); err != nil {
		return "", r, err
	}
	if err := os.Rename(tmp, pasta); err != nil {
		return "", r, err
	}
	return pasta, r, b.apagarVencidas(agora)
}

// gravar escreve um arquivo da cópia e anota a soma dele no resumo.
func gravar(pasta, nome string, r Resumo, escrever func(io.Writer) error) error {
	f, err := os.OpenFile(filepath.Join(pasta, nome), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	soma := sha256.New()
	if err := escrever(io.MultiWriter(f, soma)); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	r.Arquivos[nome] = hex.EncodeToString(soma.Sum(nil))
	return f.Close()
}

func (b *Backup) copiarImagens(ctx context.Context, w io.Writer) (n int, err error) {
	t := tar.NewWriter(w)
	err = b.Armazem.Listar(ctx, func(chave string) error {
		a, err := b.Armazem.Abrir(ctx, chave)
		if errors.Is(err, regras.ErrNaoEncontrado) {
			return nil // apagada depois de listada
		}
		if err != nil {
			return err
		}
		defer a.Close()
		conteudo, err := io.ReadAll(a)
		if err != nil {
			return err
		}
		if err := t.WriteHeader(&tar.Header{Name: chave, Mode: 0o600, Size: int64(len(conteudo))}); err != nil {
			return err
		}
		n++
		_, err = t.Write(conteudo)
		return err
	})
	if err != nil {
		return n, err
	}
	return n, t.Close()
}

// Ultima é a pasta da cópia completa mais recente.
func (b *Backup) Ultima() (string, error) {
	itens, err := os.ReadDir(b.Pasta)
	if err != nil {
		return "", err
	}
	// Os nomes começam pela data, e ReadDir os traz em ordem.
	for _, i := range slices.Backward(itens) {
		if _, err := time.Parse(formato, i.Name()); err == nil {
			return filepath.Join(b.Pasta, i.Name()), nil
		}
	}
	return "", fmt.Errorf("nenhuma cópia em %s", b.Pasta)
}

// apagarVencidas só mexe em pastas com nome de cópia, inclusive as que ficaram pela metade quando a máquina caiu. O que mais houver ali não é nosso.
func (b *Backup) apagarVencidas(agora time.Time) error {
	itens, err := os.ReadDir(b.Pasta)
	if err != nil {
		return err
	}
	for _, i := range itens {
		quando, err := time.Parse(formato, strings.TrimSuffix(i.Name(), parcial))
		if err != nil || !i.IsDir() || agora.Sub(quando) <= guarda {
			continue
		}
		if err := os.RemoveAll(filepath.Join(b.Pasta, i.Name())); err != nil {
			return fmt.Errorf("apagar a cópia vencida: %w", err)
		}
	}
	return nil
}

// Conferir lê a cópia inteira e recusa a que estiver incompleta, alterada ou for de outros bancos.
func (b *Backup) Conferir(pasta string) (r Resumo, err error) {
	texto, err := os.ReadFile(filepath.Join(pasta, arquivoResumo))
	if err != nil {
		return r, fmt.Errorf("não é uma cópia completa: %w", err)
	}
	if err := json.Unmarshal(texto, &r); err != nil {
		return r, err
	}
	nomes := []string{arquivoImgs}
	for _, banco := range b.Bancos {
		nomes = append(nomes, arquivoDo(banco))
	}
	for _, nome := range nomes {
		f, err := os.Open(filepath.Join(pasta, nome))
		if err != nil {
			return r, err
		}
		soma := sha256.New()
		_, err = io.Copy(soma, f)
		_ = f.Close()
		if err != nil {
			return r, err
		}
		if hex.EncodeToString(soma.Sum(nil)) != r.Arquivos[nome] {
			return r, fmt.Errorf("%s está danificado: a soma não confere", nome)
		}
	}
	return r, nil
}

// restaurarAoLado põe os bancos da cópia em bancos novos. Os que estão em uso não mudam.
func (b *Backup) restaurarAoLado(ctx context.Context, pasta, final string) (novos []string, err error) {
	for _, banco := range b.Bancos {
		novo := banco + final
		if err := b.Postgres.criarComo(ctx, novo, banco); err != nil {
			return novos, err
		}
		novos = append(novos, novo)
		f, err := os.Open(filepath.Join(pasta, arquivoDo(banco)))
		if err != nil {
			return novos, err
		}
		err = b.Postgres.restaurar(ctx, novo, f)
		_ = f.Close()
		if err != nil {
			return novos, fmt.Errorf("restaurar o banco %s: %w", banco, err)
		}
	}
	return novos, nil
}

// Testar restaura a cópia em bancos temporários, lê todas as imagens e apaga os bancos. Nada em uso muda.
func (b *Backup) Testar(ctx context.Context, pasta string) (r Resumo, err error) {
	if r, err = b.Conferir(pasta); err != nil {
		return r, err
	}
	novos, err := b.restaurarAoLado(ctx, pasta, "_teste_"+time.Now().UTC().Format("20060102t150405"))
	defer func() { err = errors.Join(err, b.Postgres.apagar(novos)) }()
	if err != nil {
		return r, err
	}
	for i, novo := range novos {
		if err := b.Postgres.temTabelas(ctx, novo); err != nil {
			return r, fmt.Errorf("o banco %s da cópia: %w", b.Bancos[i], err)
		}
	}
	n, err := lerImagens(pasta, func(string, []byte) error { return nil })
	if err == nil && n != r.Imagens {
		err = fmt.Errorf("a cópia tem %d imagens, e o resumo diz %d", n, r.Imagens)
	}
	return r, err
}

// Restaurar volta os bancos e as imagens ao que eram na cópia. Os bancos atuais não são apagados: ganham outro nome, devolvido em antigos.
// A API e o Zitadel precisam estar parados. As imagens enviadas depois da cópia continuam guardadas, sem uso.
func (b *Backup) Restaurar(ctx context.Context, pasta string) (antigos []string, err error) {
	if _, err := b.Conferir(pasta); err != nil {
		return nil, err
	}
	if err := b.Postgres.semUso(ctx, b.Bancos); err != nil {
		return nil, err
	}
	hora := time.Now().UTC().Format("20060102t150405")
	novos, err := b.restaurarAoLado(ctx, pasta, "_novo_"+hora)
	defer func() {
		if err != nil {
			err = errors.Join(err, b.Postgres.apagar(novos))
		}
	}()
	if err != nil {
		return nil, err
	}
	if _, err := lerImagens(pasta, func(chave string, conteudo []byte) error { return b.Armazem.Guardar(ctx, chave, conteudo) }); err != nil {
		return nil, fmt.Errorf("restaurar as imagens: %w", err)
	}
	return b.Postgres.trocar(ctx, b.Bancos, novos, "_antes_"+hora)
}

func lerImagens(pasta string, fn func(chave string, conteudo []byte) error) (n int, err error) {
	f, err := os.Open(filepath.Join(pasta, arquivoImgs))
	if err != nil {
		return 0, err
	}
	defer f.Close()
	for t := tar.NewReader(f); ; n++ {
		h, err := t.Next()
		if errors.Is(err, io.EOF) {
			return n, nil
		}
		if err != nil {
			return n, err
		}
		conteudo, err := io.ReadAll(t)
		if err != nil {
			return n, err
		}
		if err := fn(h.Name, conteudo); err != nil {
			return n, err
		}
	}
}

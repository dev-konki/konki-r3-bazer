package backup

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Postgres fala com o servidor por SQL e usa o pg_dump e o pg_restore do container dele, que são sempre da mesma versão.
type Postgres struct {
	config  *pgx.ConnConfig
	comando []string // o que vem antes de pg_dump
}

// NovoPostgres recebe o endereço de um administrador do servidor: ele cria e renomeia bancos.
func NovoPostgres(url string, comando ...string) (*Postgres, error) {
	c, err := pgx.ParseConfig(url)
	return &Postgres{c, comando}, err
}

func (p *Postgres) programa(ctx context.Context, entrada io.Reader, saida io.Writer, args ...string) error {
	args = append(append([]string{}, p.comando...), args...)
	var erros bytes.Buffer
	c := exec.CommandContext(ctx, args[0], args[1:]...)
	c.Stdin, c.Stdout, c.Stderr = entrada, saida, &erros
	if err := c.Run(); err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(erros.String()))
	}
	return nil
}

func (p *Postgres) copiar(ctx context.Context, banco string, w io.Writer) error {
	return p.programa(ctx, nil, w, "pg_dump", "-U", p.config.User, "--format=custom", banco)
}

// restaurar põe tudo ou nada.
func (p *Postgres) restaurar(ctx context.Context, banco string, r io.Reader) error {
	return p.programa(ctx, r, io.Discard, "pg_restore", "-U", p.config.User, "--single-transaction", "--dbname="+banco)
}

func (p *Postgres) em(ctx context.Context, banco string, fn func(*pgx.Conn) error) error {
	c := p.config.Copy()
	c.Database = banco
	conn, err := pgx.ConnectConfig(ctx, c)
	if err != nil {
		return err
	}
	// Espera fechar: uma conexão aberta impediria renomear ou apagar o banco.
	defer conn.Close(context.WithoutCancel(ctx))
	return fn(conn)
}

func nome(s string) string { return pgx.Identifier{s}.Sanitize() }

// criarComo faz um banco vazio, com o dono do original. Se o original não existe, como em um servidor novo, fica com o administrador.
func (p *Postgres) criarComo(ctx context.Context, novo, original string) error {
	return p.em(ctx, "postgres", func(c *pgx.Conn) error {
		dono := p.config.User
		err := c.QueryRow(ctx, `SELECT pg_get_userbyid(datdba) FROM pg_database WHERE datname = $1`, original).Scan(&dono)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		_, err = c.Exec(ctx, `CREATE DATABASE `+nome(novo)+` TEMPLATE template0 OWNER `+nome(dono))
		return err
	})
}

// apagar vale mesmo com o pedido cancelado, para não deixar restos.
func (p *Postgres) apagar(bancos []string) error {
	ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelar()
	return p.em(ctx, "postgres", func(c *pgx.Conn) (err error) {
		for _, b := range bancos {
			_, e := c.Exec(ctx, `DROP DATABASE IF EXISTS `+nome(b))
			err = errors.Join(err, e)
		}
		return err
	})
}

func (p *Postgres) temTabelas(ctx context.Context, banco string) error {
	return p.em(ctx, banco, func(c *pgx.Conn) error {
		var tem bool
		err := c.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_tables WHERE schemaname NOT IN ('pg_catalog', 'information_schema'))`).Scan(&tem)
		if err == nil && !tem {
			err = errors.New("não tem nenhuma tabela")
		}
		return err
	})
}

func (p *Postgres) semUso(ctx context.Context, bancos []string) error {
	return p.em(ctx, "postgres", func(c *pgx.Conn) error {
		var emUso []string
		if err := c.QueryRow(ctx, `SELECT array_agg(DISTINCT datname::text) FROM pg_stat_activity WHERE datname = ANY($1)`, bancos).Scan(&emUso); err != nil {
			return err
		}
		if len(emUso) > 0 {
			return fmt.Errorf("pare a API e o Zitadel antes: há conexões abertas em %s", strings.Join(emUso, ", "))
		}
		return nil
	})
}

// trocar põe os novos no lugar dos atuais, todos de uma vez ou nenhum. As permissões do banco vêm do atual.
func (p *Postgres) trocar(ctx context.Context, atuais, novos []string, final string) (antigos []string, err error) {
	err = p.em(ctx, "postgres", func(c *pgx.Conn) error {
		return pgx.BeginFunc(ctx, c, func(tx pgx.Tx) error {
			for i, atual := range atuais {
				linhas, err := tx.Query(ctx, `
					SELECT format('GRANT %s ON DATABASE %I TO %s', x.privilege_type, $2::text, CASE x.grantee WHEN 0 THEN 'PUBLIC' ELSE quote_ident(pg_get_userbyid(x.grantee)) END)
					FROM pg_database d, aclexplode(d.datacl) x WHERE d.datname = $1`, atual, novos[i])
				if err != nil {
					return err
				}
				permissoes, err := pgx.CollectRows(linhas, pgx.RowTo[string])
				if err != nil {
					return err
				}
				for _, sql := range permissoes {
					if _, err := tx.Exec(ctx, sql); err != nil {
						return err
					}
				}
				var existe bool
				if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, atual).Scan(&existe); err != nil {
					return err
				}
				if existe {
					if _, err := tx.Exec(ctx, `ALTER DATABASE `+nome(atual)+` RENAME TO `+nome(atual+final)); err != nil {
						return err
					}
					antigos = append(antigos, atual+final)
				}
				if _, err := tx.Exec(ctx, `ALTER DATABASE `+nome(novos[i])+` RENAME TO `+nome(atual)); err != nil {
					return err
				}
			}
			return nil
		})
	})
	return antigos, err
}

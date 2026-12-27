// Package registros guarda os registros de acesso ao site que o Marco Civil da Internet exige.
package registros

import (
	"context"
	"net/netip"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Acesso struct {
	Quando time.Time `json:"quando"`
	IP     string    `json:"ip"`
	Porta  int       `json:"porta"` // zero quando não se sabe
}

type Registros struct{ db *pgxpool.Pool }

func Novos(db *pgxpool.Pool) *Registros { return &Registros{db} }

// Gravar ignora os que vierem errados, para um deles não impedir os outros.
func (r *Registros) Gravar(ctx context.Context, lista []Acesso) error {
	linhas := [][]any{}
	for _, a := range lista {
		ip, err := netip.ParseAddr(a.IP)
		if err != nil || a.Quando.IsZero() {
			continue
		}
		var porta *int
		if a.Porta > 0 && a.Porta <= 65535 {
			porta = &a.Porta
		}
		// Um IPv4 pode chegar escrito como IPv6: ::ffff:10.0.0.1
		linhas = append(linhas, []any{a.Quando, ip.Unmap().WithZone(""), porta})
	}
	_, err := r.db.CopyFrom(ctx, pgx.Identifier{"registros_de_acesso"}, []string{"quando", "ip", "porta"}, pgx.CopyFromRows(linhas))
	return err
}

// ApagarAntigos tira os que passaram dos 6 meses e diz quantos eram.
func (r *Registros) ApagarAntigos(ctx context.Context) (int64, error) {
	x, err := r.db.Exec(ctx, `DELETE FROM registros_de_acesso WHERE quando < now() - interval '6 months'`)
	return x.RowsAffected(), err
}

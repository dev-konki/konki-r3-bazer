package zitadel

import (
	"net/http"
	"net/url"
	"time"
)

// ClienteHTTP leva à rede interna os pedidos ao Zitadel. De dentro de um container, o
// endereço público (localhost) não chega nele. Sem endereço interno, é um cliente comum.
func ClienteHTTP(issuer, interna string) (*http.Client, error) {
	c := &http.Client{Timeout: 10 * time.Second}
	if interna == "" {
		return c, nil
	}
	publica, err := url.Parse(issuer)
	if err != nil {
		return nil, err
	}
	destino, err := url.Parse(interna)
	if err != nil {
		return nil, err
	}
	c.Transport = desvio{publica, destino}
	return c, nil
}

type desvio struct{ publica, interna *url.URL }

func (d desvio) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Host == d.publica.Host {
		r = r.Clone(r.Context())
		r.URL.Scheme, r.URL.Host, r.Host = d.interna.Scheme, d.interna.Host, ""
		// É por aqui que o Zitadel sabe qual é o endereço público.
		r.Header.Set("x-zitadel-instance-host", d.publica.Hostname())
		r.Header.Set("x-zitadel-public-host", d.publica.Host)
	}
	return http.DefaultTransport.RoundTrip(r)
}

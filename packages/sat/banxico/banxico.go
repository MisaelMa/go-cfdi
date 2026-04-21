// Package banxico is a small client for Banxico SIE tipo de cambio series (JSON API).
package banxico

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const baseURL = "https://www.banxico.org.mx/SieAPIRest/service/v1/series"

// Moneda identifies a supported FX series.
type Moneda string

const (
	MonedaUSD Moneda = "USD"
	MonedaEUR Moneda = "EUR"
	MonedaGBP Moneda = "GBP"
	MonedaJPY Moneda = "JPY"
	MonedaCAD Moneda = "CAD"
)

// SerieBanxico maps currency to SIE series id (pesos per foreign unit).
var SerieBanxico = map[Moneda]string{
	MonedaUSD: "SF43718",
	MonedaEUR: "SF46410",
	MonedaGBP: "SF46407",
	MonedaJPY: "SF46406",
	MonedaCAD: "SF60632",
}

// TipoCambio is the latest observation for a series.
type TipoCambio struct {
	Fecha      string
	Moneda     string
	TipoCambio float64
}

// BanxicoConfig configures the REST client.
type BanxicoConfig struct {
	APIToken string
	Timeout  time.Duration
}

// BanxicoClient queries Banxico SIE.
type BanxicoClient struct {
	token     string
	timeout   time.Duration
	transport http.RoundTripper
}

// NewBanxicoClient validates config and returns a client.
func NewBanxicoClient(config BanxicoConfig) (*BanxicoClient, error) {
	if strings.TrimSpace(config.APIToken) == "" {
		return nil, fmt.Errorf("BanxicoConfig.APIToken es obligatorio")
	}
	t := config.Timeout
	if t <= 0 {
		t = 30 * time.Second
	}
	return &BanxicoClient{token: strings.TrimSpace(config.APIToken), timeout: t}, nil
}

type banxicoDato struct {
	Fecha *string `json:"fecha"`
	Dato  *string `json:"dato"`
}

type banxicoSerie struct {
	IDSerie *string       `json:"idSerie"`
	Datos   []banxicoDato `json:"datos"`
}

type banxicoJSON struct {
	Bmx *struct {
		Series []banxicoSerie `json:"series"`
	} `json:"bmx"`
}

func resolveSerie(m Moneda) (string, error) {
	id, ok := SerieBanxico[m]
	if !ok || id == "" {
		return "", fmt.Errorf("no hay serie Banxico configurada para la moneda: %s", m)
	}
	return id, nil
}

func fechaConsulta(fecha *string) string {
	if fecha != nil && strings.TrimSpace(*fecha) != "" {
		return strings.TrimSpace(*fecha)
	}
	return time.Now().UTC().Format("2006-01-02")
}

func parseTipoCambio(moneda Moneda, body []byte) (TipoCambio, error) {
	var j banxicoJSON
	if err := json.Unmarshal(body, &j); err != nil {
		return TipoCambio{}, err
	}
	if j.Bmx == nil || len(j.Bmx.Series) == 0 {
		return TipoCambio{}, fmt.Errorf("respuesta Banxico sin series")
	}
	datos := j.Bmx.Series[0].Datos
	if len(datos) == 0 {
		return TipoCambio{}, fmt.Errorf("respuesta Banxico sin observaciones en la serie solicitada")
	}
	ult := datos[len(datos)-1]
	if ult.Fecha == nil || ult.Dato == nil || *ult.Dato == "" {
		return TipoCambio{}, fmt.Errorf("respuesta Banxico sin observaciones en la serie solicitada")
	}
	if *ult.Dato == "N/E" {
		return TipoCambio{}, fmt.Errorf("Banxico reportó dato no disponible (N/E) para la fecha o serie")
	}
	v, err := parseFloatMX(*ult.Dato)
	if err != nil {
		return TipoCambio{}, fmt.Errorf("valor de tipo de cambio inválido: %s", *ult.Dato)
	}
	return TipoCambio{Fecha: *ult.Fecha, Moneda: string(moneda), TipoCambio: v}, nil
}

func parseFloatMX(s string) (float64, error) {
	s = strings.ReplaceAll(s, ",", "")
	return strconv.ParseFloat(s, 64)
}

func (c *BanxicoClient) buildURL(pathSuffix string) string {
	u, _ := url.Parse(baseURL + "/" + pathSuffix)
	q := u.Query()
	q.Set("token", c.token)
	u.RawQuery = q.Encode()
	return u.String()
}

func (c *BanxicoClient) fetchJSON(urlStr string) ([]byte, error) {
	client := &http.Client{Timeout: c.timeout, Transport: c.transport}
	req, err := http.NewRequest(http.MethodGet, urlStr, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("Banxico HTTP %d: %s", resp.StatusCode, resp.Status)
	}
	return b, nil
}

// ObtenerTipoCambio returns the fixing for a date range collapsed to latest in window (Node: datos/fecha/fecha).
func (c *BanxicoClient) ObtenerTipoCambio(moneda Moneda, fecha *string) (TipoCambio, error) {
	serie, err := resolveSerie(moneda)
	if err != nil {
		return TipoCambio{}, err
	}
	f := fechaConsulta(fecha)
	path := fmt.Sprintf("%s/datos/%s/%s", serie, f, f)
	raw, err := c.fetchJSON(c.buildURL(path))
	if err != nil {
		return TipoCambio{}, err
	}
	return parseTipoCambio(moneda, raw)
}

// ObtenerTipoCambioActual uses the /datos/oportuno endpoint.
func (c *BanxicoClient) ObtenerTipoCambioActual(moneda Moneda) (TipoCambio, error) {
	serie, err := resolveSerie(moneda)
	if err != nil {
		return TipoCambio{}, err
	}
	raw, err := c.fetchJSON(c.buildURL(serie + "/datos/oportuno"))
	if err != nil {
		return TipoCambio{}, err
	}
	return parseTipoCambio(moneda, raw)
}

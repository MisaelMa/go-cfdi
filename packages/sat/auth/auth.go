// Package auth implements SAT FIEL authentication for descarga masiva SOAP services.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	authURL   = "https://cfdidescargamasivasolicitud.clouda.sat.gob.mx/Autenticacion/Autenticacion.svc"
	soapAction = "http://DescargaMasivaTerceros.gob.mx/IAutenticacion/Autentica"
)

// SatToken is the session token returned by the SAT autenticación service.
// Raw is the SOAP token string (Node SatToken.value).
type SatToken struct {
	Raw     string
	Created time.Time
	Expires time.Time
}

// Value implements SatToken-like consumers (e.g. cfdi/cancelacion).
func (s *SatToken) Value() string { return s.Raw }

// CredentialLike matches FIEL/CSD material without importing cfdi/csd.
type CredentialLike interface {
	ToDER() []byte
	SignUTF8(data string) (signatureBase64 string, err error)
}

// Canonicalize applies a minimal exclusive-C14N-style normalization for SAT auth fragments.
func Canonicalize(xmlFragment string) string {
	result := regexp.MustCompile(`<\?xml[^?]*\?>\s*`).ReplaceAllString(xmlFragment, "")
	result = strings.ReplaceAll(result, "\r\n", "\n")
	result = strings.ReplaceAll(result, "\r", "\n")
	re := regexp.MustCompile(`<([a-zA-Z][^\s/>]*)((?:\s+[^>]*)?)(\/?)>`)
	result = re.ReplaceAllStringFunc(result, func(m string) string {
		sub := re.FindStringSubmatch(m)
		if len(sub) < 4 {
			return m
		}
		tagName, attrsStr, selfClose := sub[1], sub[2], sub[3]
		if strings.TrimSpace(attrsStr) == "" {
			return fmt.Sprintf("<%s%s>", tagName, selfClose)
		}
		attrs := parseAttributes(attrsStr)
		names := make([]string, 0, len(attrs))
		for n := range attrs {
			names = append(names, n)
		}
		sort.Strings(names)
		var b strings.Builder
		b.WriteString("<")
		b.WriteString(tagName)
		b.WriteString(" ")
		for i, n := range names {
			if i > 0 {
				b.WriteString(" ")
			}
			fmt.Fprintf(&b, `%s="%s"`, n, attrs[n])
		}
		b.WriteString(selfClose)
		b.WriteString(">")
		return b.String()
	})
	return result
}

func parseAttributes(attrsStr string) map[string]string {
	attrs := make(map[string]string)
	re := regexp.MustCompile(`([a-zA-Z_:][\w:.-]*)=["']([^"']*)["']`)
	for _, m := range re.FindAllStringSubmatch(attrsStr, -1) {
		attrs[m[1]] = m[2]
	}
	return attrs
}

// SHA256Digest returns Base64 SHA-256 of UTF-8 data.
func SHA256Digest(data string) string {
	sum := sha256.Sum256([]byte(data))
	return base64.StdEncoding.EncodeToString(sum[:])
}

// BuildAuthTokenParams are inputs for the SOAP envelope.
type BuildAuthTokenParams struct {
	CertificateBase64 string
	Created           string
	Expires           string
	Digest            string
	Signature         string
	TokenID           string
}

// BuildAuthToken builds the full Autentica SOAP envelope.
func BuildAuthToken(p BuildAuthTokenParams) string {
	return `<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" xmlns:u="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-utility-1.0.xsd">` +
		`<s:Header>` +
		`<o:Security xmlns:o="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-secext-1.0.xsd" s:mustUnderstand="1">` +
		`<u:Timestamp u:Id="_0">` +
		`<u:Created>` + p.Created + `</u:Created>` +
		`<u:Expires>` + p.Expires + `</u:Expires>` +
		`</u:Timestamp>` +
		`<o:BinarySecurityToken u:Id="` + p.TokenID + `" ValueType="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-x509-token-profile-1.0#X509v3" EncodingType="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-soap-message-security-1.0#Base64Binary">` + p.CertificateBase64 + `</o:BinarySecurityToken>` +
		`<Signature xmlns="http://www.w3.org/2000/09/xmldsig#">` +
		`<SignedInfo>` +
		`<CanonicalizationMethod Algorithm="http://www.w3.org/2001/10/xml-exc-c14n#"/>` +
		`<SignatureMethod Algorithm="http://www.w3.org/2001/04/xmldsig-more#rsa-sha256"/>` +
		`<Reference URI="#_0">` +
		`<Transforms>` +
		`<Transform Algorithm="http://www.w3.org/2001/10/xml-exc-c14n#"/>` +
		`</Transforms>` +
		`<DigestMethod Algorithm="http://www.w3.org/2001/04/xmlenc#sha256"/>` +
		`<DigestValue>` + p.Digest + `</DigestValue>` +
		`</Reference>` +
		`</SignedInfo>` +
		`<SignatureValue>` + p.Signature + `</SignatureValue>` +
		`<KeyInfo>` +
		`<o:SecurityTokenReference>` +
		`<o:Reference ValueType="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-x509-token-profile-1.0#X509v3" URI="#` + p.TokenID + `"/>` +
		`</o:SecurityTokenReference>` +
		`</KeyInfo>` +
		`</Signature>` +
		`</o:Security>` +
		`</s:Header>` +
		`<s:Body>` +
		`<Autentica xmlns="http://DescargaMasivaTerceros.gob.mx"/>` +
		`</s:Body>` +
		`</s:Envelope>`
}

// BuildTimestampFragment builds the Timestamp XML used for digesting.
func BuildTimestampFragment(created, expires string) string {
	return `<u:Timestamp xmlns:u="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-utility-1.0.xsd" u:Id="_0">` +
		`<u:Created>` + created + `</u:Created>` +
		`<u:Expires>` + expires + `</u:Expires>` +
		`</u:Timestamp>`
}

// BuildSignedInfoFragment builds SignedInfo XML for signing.
func BuildSignedInfoFragment(digest string) string {
	return `<SignedInfo xmlns="http://www.w3.org/2000/09/xmldsig#">` +
		`<CanonicalizationMethod Algorithm="http://www.w3.org/2001/10/xml-exc-c14n#"/>` +
		`<SignatureMethod Algorithm="http://www.w3.org/2001/04/xmldsig-more#rsa-sha256"/>` +
		`<Reference URI="#_0">` +
		`<Transforms>` +
		`<Transform Algorithm="http://www.w3.org/2001/10/xml-exc-c14n#"/>` +
		`</Transforms>` +
		`<DigestMethod Algorithm="http://www.w3.org/2001/04/xmlenc#sha256"/>` +
		`<DigestValue>` + digest + `</DigestValue>` +
		`</Reference>` +
		`</SignedInfo>`
}

// SatAuth performs SAT SOAP authentication with a FIEL credential.
type SatAuth struct {
	credential CredentialLike
	client     *http.Client
}

// NewSatAuth creates an auth client. client may be nil.
func NewSatAuth(credential CredentialLike, client *http.Client) *SatAuth {
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}
	return &SatAuth{credential: credential, client: client}
}

func randomTokenID() string {
	b := make([]byte, 16)
	_, _ = io.ReadFull(rand.Reader, b)
	return "uuid-" + fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// Authenticate calls the SAT and returns a session token.
func (a *SatAuth) Authenticate() (*SatToken, error) {
	now := time.Now().UTC()
	expires := now.Add(5 * time.Minute)
	createdStr := now.Format("2006-01-02T15:04:05.000") + "Z"
	expiresStr := expires.Format("2006-01-02T15:04:05.000") + "Z"

	tsFrag := BuildTimestampFragment(createdStr, expiresStr)
	digest := SHA256Digest(Canonicalize(tsFrag))
	siFrag := BuildSignedInfoFragment(digest)
	sig, err := a.credential.SignUTF8(Canonicalize(siFrag))
	if err != nil {
		return nil, err
	}
	certB64 := base64.StdEncoding.EncodeToString(a.credential.ToDER())
	envelope := BuildAuthToken(BuildAuthTokenParams{
		CertificateBase64: certB64,
		Created:           createdStr,
		Expires:           expiresStr,
		Digest:            digest,
		Signature:         sig,
		TokenID:           randomTokenID(),
	})
	req, err := http.NewRequest(http.MethodPost, authURL, strings.NewReader(envelope))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "text/xml; charset=utf-8")
	req.Header.Set("SOAPAction", soapAction)
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("SAT auth HTTP %d: %s — %s", resp.StatusCode, resp.Status, truncate(string(body), 500))
	}
	return parseToken(string(body), now, expires)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

var autenticaResultRE = regexp.MustCompile(`<[^:]*:?AutenticaResult[^>]*>([^<]+)</[^:]*:?AutenticaResult>`)

func parseToken(soap string, created, expires time.Time) (*SatToken, error) {
	m := regexp.MustCompile(`<AutenticaResult>([^<]+)</AutenticaResult>`).FindStringSubmatch(soap)
	if len(m) < 2 {
		m = autenticaResultRE.FindStringSubmatch(soap)
	}
	if len(m) < 2 {
		return nil, fmt.Errorf("no AutenticaResult in response: %s", truncate(soap, 500))
	}
	v := strings.TrimSpace(m[1])
	if v == "" {
		return nil, fmt.Errorf("empty SAT token")
	}
	return &SatToken{Raw: v, Created: created, Expires: expires}, nil
}

// Package cancelacion implements the SAT CFDI cancellation and acceptance/rejection SOAP clients.
package cancelacion

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// MotivoCancelacion (Anexo 20).
type MotivoCancelacion string

const (
	MotivoConRelacion  MotivoCancelacion = "01"
	MotivoSinRelacion  MotivoCancelacion = "02"
	MotivoNoOperacion  MotivoCancelacion = "03"
	MotivoFacturaGlobal MotivoCancelacion = "04"
)

// EstatusCancelacion represents SAT UUID cancellation status.
type EstatusCancelacion string

const (
	EstatusEnProceso           EstatusCancelacion = "EnProceso"
	EstatusCancelado           EstatusCancelacion = "Cancelado"
	EstatusCancelacionRechazada EstatusCancelacion = "Rechazada"
	EstatusPlazo               EstatusCancelacion = "Plazo"
)

// RespuestaAceptacionRechazo is the receiver response to a cancellation request.
type RespuestaAceptacionRechazo string

const (
	RespuestaAceptacion RespuestaAceptacionRechazo = "Aceptacion"
	RespuestaRechazo    RespuestaAceptacionRechazo = "Rechazo"
)

// CancelacionParams holds cancellation request fields.
type CancelacionParams struct {
	RfcEmisor         string
	UUID              string
	Motivo            MotivoCancelacion
	FolioSustitucion  string // required when Motivo == MotivoConRelacion
}

// CancelacionResult is returned by CancelaCFD.
type CancelacionResult struct {
	UUID       string
	Estatus    EstatusCancelacion
	CodEstatus string
	Mensaje    string
}

// AceptacionRechazoParams for ProcesarRespuesta.
type AceptacionRechazoParams struct {
	RfcReceptor string
	UUID        string
	Respuesta   RespuestaAceptacionRechazo
}

// AceptacionRechazoResult is returned by aceptar/rechazar.
type AceptacionRechazoResult struct {
	UUID       string
	CodEstatus string
	Mensaje    string
}

// PendientesResult is one pending cancellation row.
type PendientesResult struct {
	UUID           string
	RfcEmisor      string
	FechaSolicitud string
}

// CertificateLike is satisfied by CSD/FIEL certificate wrappers.
type CertificateLike interface {
	ToDER() []byte
	ToPEM() string
	SerialNumber() string
}

// CredentialLike signs payloads and exposes certificate data (duck-typed like Node).
type CredentialLike interface {
	Certificate() CertificateLike
	Sign(data string) (signatureBase64 string, err error)
	RFC() string
}

// SatTokenLike is a SAT session / SOAP token (e.g. from sat/auth).
type SatTokenLike interface {
	Value() string
}

const (
	urlCancelar          = "https://cancelacfd.sat.gob.mx/CancelaCFDService.svc"
	urlAceptacionRechazo = "https://cancelacfd.sat.gob.mx/AceptacionRechazo/AceptacionRechazoService.svc"

	soapActionCancelar          = "http://cancelacfd.sat.gob.mx/ICancelaCFDService/CancelaCFD"
	soapActionAceptacionRechazo = "http://cancelacfd.sat.gob.mx/IAceptacionRechazoService/ProcesarRespuesta"
	soapActionPendientes        = "http://cancelacfd.sat.gob.mx/IAceptacionRechazoService/ConsultaPendientes"

	timeout = 60 * time.Second
)

// CancelacionCfdi is the SAT cancellation web service client.
type CancelacionCfdi struct {
	token      SatTokenLike
	credential CredentialLike
	httpClient *http.Client
}

// NewCancelacionCfdi builds a client. httpClient may be nil to use default with timeout.
func NewCancelacionCfdi(token SatTokenLike, credential CredentialLike, httpClient *http.Client) *CancelacionCfdi {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: timeout}
	}
	return &CancelacionCfdi{token: token, credential: credential, httpClient: httpClient}
}

func (c *CancelacionCfdi) signComponents(content string) (cert, signatureValue, serialNumber string, err error) {
	sig, err := c.credential.Sign(content)
	if err != nil {
		return "", "", "", err
	}
	pemCert := c.credential.Certificate().ToPEM()
	cert = strings.ReplaceAll(pemCert, "-----BEGIN CERTIFICATE-----", "")
	cert = strings.ReplaceAll(cert, "-----END CERTIFICATE-----", "")
	cert = strings.ReplaceAll(strings.TrimSpace(cert), "\n", "")
	serialNumber = c.credential.Certificate().SerialNumber()
	return cert, sig, serialNumber, nil
}

// Cancelar cancels a CFDI at SAT.
func (c *CancelacionCfdi) Cancelar(params CancelacionParams) (CancelacionResult, error) {
	rfcEmisor := params.RfcEmisor
	if rfcEmisor == "" {
		rfcEmisor = c.credential.RFC()
	}
	fecha := time.Now().UTC().Format("2006-01-02T15:04:05")
	content := fmt.Sprintf("CancelaCFD-%s", params.UUID)
	cert, sig, serial, err := c.signComponents(content)
	if err != nil {
		return CancelacionResult{}, err
	}
	cancelXML := BuildCancelacionXML(params, rfcEmisor, fecha, cert, sig, serial)
	body := BuildCancelarRequest(cancelXML, c.token.Value(), cert, sig)
	xmlResp, err := c.post(urlCancelar, soapActionCancelar, body)
	if err != nil {
		return CancelacionResult{}, err
	}
	return ParseCancelarResponse(xmlResp)
}

// AceptarRechazar accepts or rejects a third-party cancellation.
func (c *CancelacionCfdi) AceptarRechazar(params AceptacionRechazoParams) (AceptacionRechazoResult, error) {
	fecha := time.Now().UTC().Format("2006-01-02T15:04:05")
	content := fmt.Sprintf("AceptacionRechazo-%s", params.UUID)
	cert, sig, _, err := c.signComponents(content)
	if err != nil {
		return AceptacionRechazoResult{}, err
	}
	body := BuildAceptacionRechazoRequest(params, c.token.Value(), cert, sig, fecha)
	xmlResp, err := c.post(urlAceptacionRechazo, soapActionAceptacionRechazo, body)
	if err != nil {
		return AceptacionRechazoResult{}, err
	}
	return ParseAceptacionRechazoResponse(xmlResp)
}

// ConsultarPendientes lists CFDIs pending accept/reject.
func (c *CancelacionCfdi) ConsultarPendientes() ([]PendientesResult, error) {
	rfcReceptor := c.credential.RFC()
	content := fmt.Sprintf("ConsultaPendientes-%s", rfcReceptor)
	cert, sig, _, err := c.signComponents(content)
	if err != nil {
		return nil, err
	}
	body := BuildConsultaPendientesRequest(rfcReceptor, c.token.Value(), cert, sig)
	xmlResp, err := c.post(urlAceptacionRechazo, soapActionPendientes, body)
	if err != nil {
		return nil, err
	}
	return ParsePendientesResponse(xmlResp)
}

func (c *CancelacionCfdi) post(url, soapAction, body string) (string, error) {
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "text/xml; charset=utf-8")
	req.Header.Set("SOAPAction", fmt.Sprintf(`"%s"`, soapAction))
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("red al conectar con el servicio de cancelacion: %w", err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("webservice de cancelacion HTTP %d: %s", resp.StatusCode, resp.Status)
	}
	return string(b), nil
}

// BuildCancelacionXML builds the signed cancellation payload XML (inner document).
func BuildCancelacionXML(params CancelacionParams, rfcEmisor, fecha, cert, signatureValue, serialNumber string) string {
	folioAttr := ""
	if params.Motivo == MotivoConRelacion && params.FolioSustitucion != "" {
		folioAttr = fmt.Sprintf(` FolioSustitucion="%s"`, params.FolioSustitucion)
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<Cancelacion xmlns="http://cancelacfd.sat.gob.mx"
             xmlns:xsd="http://www.w3.org/2001/XMLSchema"
             xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
             RfcEmisor="%s"
             Fecha="%s">
  <Folios>
    <Folio UUID="%s"
           Motivo="%s"%s/>
  </Folios>
  <Signature xmlns="http://www.w3.org/2000/09/xmldsig#">
    <SignedInfo>
      <CanonicalizationMethod Algorithm="http://www.w3.org/TR/2001/REC-xml-c14n-20010315"/>
      <SignatureMethod Algorithm="http://www.w3.org/2001/04/xmldsig-more#rsa-sha256"/>
      <Reference URI="">
        <Transforms>
          <Transform Algorithm="http://www.w3.org/2000/09/xmldsig#enveloped-signature"/>
        </Transforms>
        <DigestMethod Algorithm="http://www.w3.org/2001/04/xmlenc#sha256"/>
        <DigestValue></DigestValue>
      </Reference>
    </SignedInfo>
    <SignatureValue>%s</SignatureValue>
    <KeyInfo>
      <X509Data>
        <X509IssuerSerial>
          <X509SerialNumber>%s</X509SerialNumber>
        </X509IssuerSerial>
        <X509Certificate>%s</X509Certificate>
      </X509Data>
    </KeyInfo>
  </Signature>
</Cancelacion>`, rfcEmisor, fecha, params.UUID, params.Motivo, folioAttr, signatureValue, serialNumber, cert)
}

// BuildCancelarRequest wraps cancellation XML in a SOAP envelope.
func BuildCancelarRequest(cancelacionXML, token, cert, signatureValue string) string {
	escaped := escapeXMLContent(cancelacionXML)
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"
            xmlns:u="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-utility-1.0.xsd">
  <s:Header>
    <o:Security xmlns:o="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-secext-1.0.xsd"
                s:mustUnderstand="1">
      <u:Timestamp>
        <u:Created>%s</u:Created>
      </u:Timestamp>
      <o:BinarySecurityToken
        ValueType="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-x509-token-profile-1.0#X509v3"
        EncodingType="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-soap-message-security-1.0#Base64Binary">
        %s
      </o:BinarySecurityToken>
    </o:Security>
  </s:Header>
  <s:Body>
    <CancelaCFD xmlns="http://tempuri.org/">
      <Cancelacion>%s</Cancelacion>
    </CancelaCFD>
  </s:Body>
</s:Envelope>`, token, cert, escaped)
}

// BuildAceptacionRechazoRequest builds the ProcesarRespuesta SOAP body.
func BuildAceptacionRechazoRequest(params AceptacionRechazoParams, token, cert, signatureValue, fecha string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"
            xmlns:u="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-utility-1.0.xsd">
  <s:Header>
    <o:Security xmlns:o="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-secext-1.0.xsd"
                s:mustUnderstand="1">
      <u:Timestamp>
        <u:Created>%s</u:Created>
      </u:Timestamp>
      <o:BinarySecurityToken
        ValueType="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-x509-token-profile-1.0#X509v3"
        EncodingType="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-soap-message-security-1.0#Base64Binary">
        %s
      </o:BinarySecurityToken>
    </o:Security>
  </s:Header>
  <s:Body>
    <ProcesarRespuesta xmlns="http://cancelacfd.sat.gob.mx/">
      <RfcReceptor>%s</RfcReceptor>
      <UUID>%s</UUID>
      <Respuesta>%s</Respuesta>
      <Fecha>%s</Fecha>
      <Signature xmlns="http://www.w3.org/2000/09/xmldsig#">
        <SignedInfo>
          <CanonicalizationMethod Algorithm="http://www.w3.org/TR/2001/REC-xml-c14n-20010315"/>
          <SignatureMethod Algorithm="http://www.w3.org/2001/04/xmldsig-more#rsa-sha256"/>
          <Reference URI="">
            <Transforms>
              <Transform Algorithm="http://www.w3.org/2000/09/xmldsig#enveloped-signature"/>
            </Transforms>
            <DigestMethod Algorithm="http://www.w3.org/2001/04/xmlenc#sha256"/>
            <DigestValue></DigestValue>
          </Reference>
        </SignedInfo>
        <SignatureValue>%s</SignatureValue>
        <KeyInfo>
          <X509Data>
            <X509Certificate>%s</X509Certificate>
          </X509Data>
        </KeyInfo>
      </Signature>
    </ProcesarRespuesta>
  </s:Body>
</s:Envelope>`, token, cert, params.RfcReceptor, params.UUID, params.Respuesta, fecha, signatureValue, cert)
}

// BuildConsultaPendientesRequest builds ConsultaPendientes SOAP envelope.
func BuildConsultaPendientesRequest(rfcReceptor, token, cert, signatureValue string) string {
	_ = signatureValue // Reserved for signed-body variants; token + cert match Node client envelope.
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"
            xmlns:u="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-utility-1.0.xsd">
  <s:Header>
    <o:Security xmlns:o="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-secext-1.0.xsd"
                s:mustUnderstand="1">
      <u:Timestamp>
        <u:Created>%s</u:Created>
      </u:Timestamp>
      <o:BinarySecurityToken
        ValueType="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-x509-token-profile-1.0#X509v3"
        EncodingType="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-soap-message-security-1.0#Base64Binary">
        %s
      </o:BinarySecurityToken>
    </o:Security>
  </s:Header>
  <s:Body>
    <ConsultaPendientes xmlns="http://cancelacfd.sat.gob.mx/">
      <RfcReceptor>%s</RfcReceptor>
    </ConsultaPendientes>
  </s:Body>
</s:Envelope>`, token, cert, rfcReceptor)
}

func escapeXMLContent(xml string) string {
	xml = strings.ReplaceAll(xml, "&", "&amp;")
	xml = strings.ReplaceAll(xml, "<", "&lt;")
	xml = strings.ReplaceAll(xml, ">", "&gt;")
	return xml
}

var attrPattern = regexp.MustCompile(`([a-zA-Z0-9_]+)="([^"]*)"`)

func extractTag(xml, localName string) string {
	re := regexp.MustCompile(`<(?:[a-zA-Z0-9_]+:)?` + regexp.QuoteMeta(localName) + `[^>]*>([\s\S]*?)</(?:[a-zA-Z0-9_]+:)?` + regexp.QuoteMeta(localName) + `>`)
	m := re.FindStringSubmatch(xml)
	if len(m) > 1 {
		return strings.TrimSpace(m[1])
	}
	return ""
}

func extractAttr(xml, attrName string) string {
	for _, m := range attrPattern.FindAllStringSubmatch(xml, -1) {
		if strings.EqualFold(m[1], attrName) {
			return m[2]
		}
	}
	return ""
}

// ParseCancelarResponse parses CancelaCFD SOAP response.
func ParseCancelarResponse(xml string) (CancelacionResult, error) {
	if strings.Contains(xml, "<faultcode>") || strings.Contains(xml, ":Fault>") {
		return CancelacionResult{}, fmt.Errorf("SOAP Fault: %s", extractTag(xml, "faultstring"))
	}
	folioTag := extractTag(xml, "Folio")
	if folioTag == "" {
		folioTag = extractTag(xml, "CancelaCFDResult")
	}
	block := folioTag
	if block == "" {
		block = xml
	}
	uuid := extractAttr(block, "UUID")
	if uuid == "" {
		uuid = extractAttr(xml, "UUID")
	}
	estatusRaw := extractAttr(block, "EstatusUUID")
	if estatusRaw == "" {
		estatusRaw = extractAttr(xml, "EstatusUUID")
	}
	codEstatus := extractAttr(xml, "CodEstatus")
	if codEstatus == "" {
		codEstatus = extractTag(xml, "CodEstatus")
	}
	mensaje := extractAttr(xml, "Mensaje")
	if mensaje == "" {
		mensaje = extractTag(xml, "Mensaje")
	}
	estatus := EstatusEnProceso
	switch estatusRaw {
	case "201", "Cancelado":
		estatus = EstatusCancelado
	case "202", "EnProceso":
		estatus = EstatusEnProceso
	}
	return CancelacionResult{UUID: uuid, Estatus: estatus, CodEstatus: codEstatus, Mensaje: mensaje}, nil
}

// ParseAceptacionRechazoResponse parses ProcesarRespuesta output.
func ParseAceptacionRechazoResponse(xml string) (AceptacionRechazoResult, error) {
	if strings.Contains(xml, "<faultcode>") || strings.Contains(xml, ":Fault>") {
		return AceptacionRechazoResult{}, fmt.Errorf("SOAP Fault: %s", extractTag(xml, "faultstring"))
	}
	uuid := extractAttr(xml, "UUID")
	if uuid == "" {
		uuid = extractTag(xml, "UUID")
	}
	codEstatus := extractAttr(xml, "CodEstatus")
	if codEstatus == "" {
		codEstatus = extractTag(xml, "CodEstatus")
	}
	mensaje := extractAttr(xml, "Mensaje")
	if mensaje == "" {
		mensaje = extractTag(xml, "Mensaje")
	}
	return AceptacionRechazoResult{UUID: uuid, CodEstatus: codEstatus, Mensaje: mensaje}, nil
}

// ParsePendientesResponse parses ConsultaPendientes list.
func ParsePendientesResponse(xml string) ([]PendientesResult, error) {
	if strings.Contains(xml, "<faultcode>") || strings.Contains(xml, ":Fault>") {
		return nil, fmt.Errorf("SOAP Fault: %s", extractTag(xml, "faultstring"))
	}
	re := regexp.MustCompile(`<(?:[a-zA-Z0-9_]+:)?UUID[^>]*>([^<]+)</(?:[a-zA-Z0-9_]+:)?UUID>`)
	var out []PendientesResult
	for _, idx := range re.FindAllStringIndex(xml, -1) {
		match := re.FindStringSubmatch(xml[idx[0]:idx[1]])
		if len(match) < 2 {
			continue
		}
		start := idx[0] - 500
		if start < 0 {
			start = 0
		}
		end := idx[1] + 500
		if end > len(xml) {
			end = len(xml)
		}
		block := xml[start:end]
		out = append(out, PendientesResult{
			UUID:           strings.TrimSpace(match[1]),
			RfcEmisor:      firstNonEmpty(extractTag(block, "RfcEmisor"), extractAttr(block, "RfcEmisor")),
			FechaSolicitud: firstNonEmpty(extractTag(block, "FechaSolicitud"), extractAttr(block, "FechaSolicitud")),
		})
	}
	return out, nil
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

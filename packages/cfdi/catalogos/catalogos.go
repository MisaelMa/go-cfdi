// Package catalogos holds SAT catalog codes (FormaPago, UsoCFDI, régimen fiscal, etc.).
package catalogos

// FormaPago SAT c_FormaPago.
type FormaPago string

const (
	FormaPagoEfectivo                  FormaPago = "01"
	FormaPagoChequeNominativo          FormaPago = "02"
	FormaPagoTransferenciaElectronica  FormaPago = "03"
	FormaPagoTarjetaCredito            FormaPago = "04"
	FormaPagoMonederoElectronico       FormaPago = "05"
	FormaPagoDineroElectronico         FormaPago = "06"
	FormaPagoValesDespensa             FormaPago = "08"
	FormaPagoDacionEnPago              FormaPago = "12"
	FormaPagoSubrogacion               FormaPago = "13"
	FormaPagoConsignacion              FormaPago = "14"
	FormaPagoCondonacion               FormaPago = "15"
	FormaPagoCompensacion              FormaPago = "17"
	FormaPagoNovacion                  FormaPago = "23"
	FormaPagoConfusion                 FormaPago = "24"
	FormaPagoRemisionDeuda             FormaPago = "25"
	FormaPagoPrescripcionCaducidad     FormaPago = "26"
	FormaPagoASatisfaccionAcreedor     FormaPago = "27"
	FormaPagoTarjetaDebito             FormaPago = "28"
	FormaPagoTarjetaServicios          FormaPago = "29"
	FormaPagoPorDefinir                FormaPago = "99"
)

// FormaPagoEntry pairs code with human label (mirrors FormaPagoList in Node).
type FormaPagoEntry struct {
	Label string
	Value string
}

// FormaPagoList is the SAT forma de pago catalog with labels.
var FormaPagoList = []FormaPagoEntry{
	{"Efectivo", "01"},
	{"Cheque nominativo", "02"},
	{"Transferencia electrónica de fondos", "03"},
	{"Tarjeta de crédito", "04"},
	{"Monedero electrónico", "05"},
	{"Dinero electrónico", "06"},
	{"Vales de despensa", "08"},
	{"Dación en pago", "12"},
	{"Pago por subrogación", "13"},
	{"Pago por consignación", "14"},
	{"Condonación", "15"},
	{"Compensación", "17"},
	{"Novación", "23"},
	{"Confusión", "24"},
	{"Remisión de deuda", "25"},
	{"Prescripción o caducidad", "26"},
	{"A satisfacción del acreedor", "27"},
	{"Tarjeta de débito", "28"},
	{"Tarjeta de servicios", "29"},
	{"Por definir", "99"},
}

// ExportacionEnum c_Exportacion.
type ExportacionEnum string

const (
	ExportacionNoAplica   ExportacionEnum = "01"
	ExportacionDefinitiva ExportacionEnum = "02"
	ExportacionTemporal   ExportacionEnum = "03"
)

// ExportacionEntry describes exportación type.
type ExportacionEntry struct {
	Descripcion string
	Value       string
}

// Exportacion mirrors Node exportacion[].
var Exportacion = []ExportacionEntry{
	{"No aplica", "01"},
	{"Definitiva", "02"},
	{"Temporal", "03"},
}

// MetodoPago c_MetodoPago.
type MetodoPago string

const (
	MetodoPagoPUE MetodoPago = "PUE"
	MetodoPagoPPD MetodoPago = "PPD"
)

// MetodoPagoEntry is a labeled método de pago.
type MetodoPagoEntry struct {
	Label string
	Value string
}

// MetodoPagoList mirrors Node.
var MetodoPagoList = []MetodoPagoEntry{
	{"Pago en una sola exhibición", "PUE"},
	{"Pago en parcialidades o diferido", "PPD"},
}

// TipoComprobante c_TipoDeComprobante.
type TipoComprobante string

const (
	TipoComprobanteIngreso   TipoComprobante = "I"
	TipoComprobanteEgreso    TipoComprobante = "E"
	TipoComprobanteTraslado  TipoComprobante = "T"
	TipoComprobantePago      TipoComprobante = "P"
	TipoComprobanteNomina    TipoComprobante = "N"
)

// TipoComprobanteEntry is a labeled tipo de comprobante.
type TipoComprobanteEntry struct {
	Label string
	Value string
}

// TipoComprobanteList mirrors Node.
var TipoComprobanteList = []TipoComprobanteEntry{
	{"Ingreso", "I"},
	{"Egreso", "E"},
	{"Translado", "T"},
	{"Nómina", "N"},
	{"Pago", "P"},
}

// Impuesto c_Impuesto.
type Impuesto string

const (
	ImpuestoISR  Impuesto = "001"
	ImpuestoIVA  Impuesto = "002"
	ImpuestoIEPS Impuesto = "003"
)

// ImpuestoEntry is a labeled impuesto.
type ImpuestoEntry struct {
	Label string
	Value string
}

// ImpuestoList mirrors Node.
var ImpuestoList = []ImpuestoEntry{
	{"ISR", "001"},
	{"IVA", "002"},
	{"IEPS", "003"},
}

// UsoCFDI c_UsoCFDI.
type UsoCFDI string

const (
	UsoCFDIAdquisicionMercancias                    UsoCFDI = "G01"
	UsoCFDIDevolucionesDescuentos                   UsoCFDI = "G02"
	UsoCFDIGastosEnGeneral                          UsoCFDI = "G03"
	UsoCFDIConstrucciones                           UsoCFDI = "I01"
	UsoCFDIMobiliarioEquipoOficina                  UsoCFDI = "I02"
	UsoCFDIEquipoTransporte                         UsoCFDI = "I03"
	UsoCFDIEquipoComputo                            UsoCFDI = "I04"
	UsoCFDIDadosTroquelesHerramental                UsoCFDI = "I05"
	UsoCFDIComunicacionesTelefonicas                UsoCFDI = "I06"
	UsoCFDIComunicacionesSatelitales                UsoCFDI = "I07"
	UsoCFDIOtraMaquinaria                           UsoCFDI = "I08"
	UsoCFDIHonorariosMedicos                        UsoCFDI = "D01"
	UsoCFDIGastosMedicosIncapacidad                 UsoCFDI = "D02"
	UsoCFDIGastosFunerarios                         UsoCFDI = "D03"
	UsoCFDIDonativos                                UsoCFDI = "D04"
	UsoCFDIInteresesCreditosHipotecarios            UsoCFDI = "D05"
	UsoCFDIAportacionesVoluntariasSAR               UsoCFDI = "D06"
	UsoCFDIPrimasSegurosGastosMedicos               UsoCFDI = "D07"
	UsoCFDIGastosTransportacionEscolar              UsoCFDI = "D08"
	UsoCFDICuentasAhorroPensiones                   UsoCFDI = "D09"
	UsoCFDIServiciosEducativos                      UsoCFDI = "D10"
	UsoCFDIPorDefinir                             UsoCFDI = "P01"
	UsoCFDISinEfectosFiscales                      UsoCFDI = "S01"
	UsoCFDIPagos                                   UsoCFDI = "CP01"
	UsoCFDINomina                                  UsoCFDI = "CN01"
)

// UsoCFDIEntry is a labeled uso CFDI.
type UsoCFDIEntry struct {
	Value string
	Label string
}

// UsoCFDIList mirrors Node usoCFDIList (plus codes present only on the enum).
var UsoCFDIList = []UsoCFDIEntry{
	{"G01", "Adquisición de mercancias"},
	{"G02", "Devoluciones, descuentos o bonificaciones"},
	{"G03", "Gastos en general"},
	{"I01", "Construcciones"},
	{"I02", "Mobilario y equipo de oficina por inversiones"},
	{"I03", "Equipo de transporte"},
	{"I04", "Equipo de computo y accesorios"},
	{"I05", "Dados, troqueles, moldes, matrices y herramental"},
	{"I06", "Comunicaciones telefónicas"},
	{"I07", "Comunicaciones satelitales"},
	{"I08", "Otra maquinaria y equipo"},
	{"D01", "Honorarios médicos, dentales y gastos hospitalarios."},
	{"D02", "Gastos médicos por incapacidad o discapacidad"},
	{"D03", "Gastos funerales."},
	{"D04", "Donativos."},
	{"D05", "Intereses reales efectivamente pagados por créditos hipotecarios (casa habitación)."},
	{"D06", "Aportaciones voluntarias al SAR."},
	{"D07", "Primas por seguros de gastos médicos."},
	{"D08", "Gastos de transportación escolar obligatoria."},
	{"D09", "Depósitos en cuentas para el ahorro, primas que tengan como base planes de pensiones."},
	{"D10", "Pagos por servicios educativos (colegiaturas)"},
	{"P01", "Por definir"},
	{"S01", "Sin efectos fiscales"},
	{"CP01", "Pagos"},
	{"CN01", "Nómina"},
}

// RegimenPersonType matches personType in RegimenFiscalList.
type RegimenPersonType struct {
	Fisica string
	Moral  string
}

// RegimenFiscal is one SAT régimen fiscal row.
type RegimenFiscal struct {
	Descripcion string
	EndingDate  string
	StartDate   string
	Value       int
	PersonType  RegimenPersonType
}

// RegimenFiscalList mirrors Node RegimenFiscalList.
var RegimenFiscalList = []RegimenFiscal{
	{"General de Ley Personas Morales", "", "12/11/2016", 601, RegimenPersonType{"No", "Sí"}},
	{"Personas Morales con Fines no Lucrativos", "", "12/11/2016", 603, RegimenPersonType{"No", "Sí"}},
	{"Sueldos y Salarios e Ingresos Asimilados a Salarios", "", "12/11/2016", 605, RegimenPersonType{"Sí", "No"}},
	{"Arrendamiento", "", "12/11/2016", 606, RegimenPersonType{"Sí", "No"}},
	{"Régimen de Enajenación o Adquisición de Bienes", "", "12/11/2016", 607, RegimenPersonType{"No", "Sí"}},
	{"Demás ingresos", "", "12/11/2016", 608, RegimenPersonType{"Sí", "No"}},
	{"Consolidación", "31/12/2019", "12/11/2016", 609, RegimenPersonType{"No", "Sí"}},
	{"Residentes en el Extranjero sin Establecimiento Permanente en México", "", "12/11/2016", 610, RegimenPersonType{"Sí", "Sí"}},
	{"Ingresos por Dividendos (socios y accionistas)", "", "12/11/2016", 611, RegimenPersonType{"Sí", "No"}},
	{"Personas Físicas con Actividades Empresariales y Profesionales", "", "12/11/2016", 612, RegimenPersonType{"Sí", "No"}},
	{"Ingresos por intereses", "", "12/11/2016", 614, RegimenPersonType{"Sí", "No"}},
	{"Régimen de los ingresos por obtención de premios", "", "12/11/2016", 615, RegimenPersonType{"Sí", "No"}},
	{"Sin obligaciones fiscales", "", "12/11/2016", 616, RegimenPersonType{"Sí", "No"}},
	{"Sociedades Cooperativas de Producción que optan por diferir sus ingresos", "", "12/11/2016", 620, RegimenPersonType{"No", "Sí"}},
	{"Incorporación Fiscal", "", "12/11/2016", 621, RegimenPersonType{"Sí", "No"}},
	{"Actividades Agrícolas, Ganaderas, Silvícolas y Pesqueras", "", "12/11/2016", 622, RegimenPersonType{"Sí", "Sí"}},
	{"Opcional para Grupos de Sociedades", "", "12/11/2016", 623, RegimenPersonType{"No", "Sí"}},
	{"Coordinados", "", "12/11/2016", 624, RegimenPersonType{"No", "Sí"}},
	{"Régimen de las Actividades Empresariales con ingresos a través de Plataformas Tecnológicas", "", "01/06/2020", 625, RegimenPersonType{"Sí", "No"}},
	{"Hidrocarburos", "", "01/01/2024", 628, RegimenPersonType{"No", "Sí"}},
	{"De los Regímenes Fiscales Preferentes y de las Empresas Multinacionales", "", "01/01/2024", 629, RegimenPersonType{"Sí", "No"}},
	{"Enajenación de acciones en bolsa de valores", "", "01/01/2024", 630, RegimenPersonType{"Sí", "No"}},
}

// Package hr provides additional templates and helper methods
// for the Croatian tax regime.
package hr

import (
	"github.com/invopop/gobl.html/internal"
	"github.com/invopop/gobl/cbc"
)

// Extensions that gobl.hr.fiskal's addon/fiskal package requires on the
// supplier of a B2C invoice fiscalized with CIS. Copied, like the stamp
// keys, until that package can be imported.
const (
	extKeyPremises cbc.Key = "hr-fiskal-premises"
	extKeyDevice   cbc.Key = "hr-fiskal-device"
)

// InvoiceNumber provides the number of a fiscalized invoice in the form the
// Fiscalization Act (Art. 9(1)) asks for: the sequential number, the
// business premises label and the device label, such as "1001/POS1/1". It
// is empty for an invoice with no code or without both labels.
//
// The invoice series is left out: it only names the counter that numbers
// the invoice, either the premises or the premises and device, and every
// receipt carries the device label whichever counter numbers it.
func InvoiceNumber(doc internal.Document) string {
	code := doc.GetCode()
	labels := doc.GetSupplier().Ext
	premises := labels.Get(extKeyPremises)
	device := labels.Get(extKeyDevice)
	if code == cbc.CodeEmpty || premises == cbc.CodeEmpty || device == cbc.CodeEmpty {
		return ""
	}
	return code.String() + "/" + premises.String() + "/" + device.String()
}

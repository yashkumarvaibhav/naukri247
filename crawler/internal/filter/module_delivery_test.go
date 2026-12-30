package filter

import (
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
)

func TestIntegratedModuleDuties(t *testing.T) {
	const delivery = "Configure purchasing and inventory. Validate integrated flows from goods receipt to the general ledger. Troubleshoot interface failures and correct mapping errors."
	for _, work := range []string{
		delivery,
		"Configure purchasing and inventory management modules. Design integrated ledger flows and troubleshoot interface issues.",
		"Purchasing and inventory configuration. Test integrated flows with accounts payable and the general ledger. Troubleshoot interface errors.",
		"Configure purchasing and inventory modules. Test integrated flows between inventory, accounts payable and the general ledger.",
		"Configure procurement workflows and inventory valuation rules. Troubleshoot the interfaces to accounts payable.",
		"Configuration of purchasing and inventory management. Resolve interface errors in the general ledger feed.",
		"Configure purchase order approvals and stock movements. Map inventory postings to the general ledger and troubleshoot failed interfaces.",
		"Design and test integrated posting flows from inventory to the general ledger. Diagnose interface failures and repair field mappings.",
	} {
		for _, title := range []string{"Functional Consultant", "Analyst"} {
			d := ClassifyWithBoilerplate(title, "Finance", "Responsibilities\n"+work, nil)
			if !d.Keep || d.Unsure || d.Stage != StageJD || !sameSet(d.Domains, []string{DomainSoftware}) ||
				!sameSet(d.Subdomains, []string{"it_systems"}) || len(d.Primary) != 1 || d.Primary[0].Provenance != "duties" {
				t.Errorf("%s / %s: %+v", title, work, d)
			}
		}
	}
	repeated := jd.Boilerplate{}
	for _, id := range []string{"A", "B", "C"} {
		repeated.Observe(id + "\n" + delivery)
	}
	for _, work := range []string{
		"Configure purchasing and inventory reports. Review integrated ledger flows and escalate interface failures.",
		"Use purchasing and inventory modules. Process invoices and reconcile integrated flows to the general ledger. Report failed interfaces to support.",
		"Configure purchasing reports and inventory spreadsheets. Reconcile the general ledger and escalate interface issues.",
		"Use the configured purchasing and inventory workflows. Check integrated ledger flows. Log interface failures.",
		"Maintain inventory records in ERP. Process purchase orders, verify invoices and reconcile general ledger balances.",
		"Configure purchasing report filters in ERP. Review integrated flows to the general ledger and notify the interface troubleshooting team.",
		"Process invoices and maintain the general ledger.\nPreferred\nConfigure purchasing and inventory. Troubleshoot interface errors.",
		"Use purchasing and inventory to process invoices.\nRequirements\nExperience configuring purchasing and inventory and troubleshooting interfaces.",
		delivery + "\nProcess invoices and reconcile the general ledger.",
	} {
		d := ClassifyWithBoilerplate("Functional Consultant", "Finance", "Responsibilities\n"+work, repeated)
		if d.Keep {
			t.Errorf("routine or non-duty evidence promoted: %s: %+v", work, d)
		}
	}
}

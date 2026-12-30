package filter

import (
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
)

func TestEnterpriseSystemsCombinationDuties(t *testing.T) {
	const fullConsultant = "Configure Purchasing (requisitions, vendor onboarding, RFQs, purchase orders, blanket agreements, three-way matching, approvals, goods receipts, and supplier returns), Inventory (stock movements, warehouse bins, lot and serial tracking, cycle counts, transfers, replenishment, and valuation methods), and Order Management (sales orders, credit holds, pricing rules, backorders, shipments, and invoicing schedules) modules. Design integrated end-to-end business process flows covering requisitions, purchase orders, receiving, putaway, landed costs, invoicing, inventory valuation adjustments, intercompany transfers, and period-end accruals through to the general ledger. Troubleshoot data migration and outbound interface errors across connected systems. Own functional design, integration testing, and cutover."

	for _, work := range []string{
		fullConsultant,
		// Modules with long covering clauses (not parentheticals).
		"Configure the Purchasing module covering requisitions, RFQs, supplier evaluation, purchase orders, receipts, and approvals, and the Inventory Management module covering stock transfers, warehouse bins, lot tracking, cycle counts, replenishment, and valuation rules. Own functional design and cutover.",
		// Long integrated flow ending in general ledger + dual-issue interface phrase.
		"Design integrated end-to-end business process flows covering requisitions, purchase orders, vendor receipts, three-way invoice matching, landed cost allocations, intercompany stock transfers, warehouse adjustments, returns, and period-end accruals through to the general ledger. Diagnose and resolve posting and interface failures.",
		// Single named business module + dual-issue interface phrase.
		"Configure the Accounts Payable module (vendor onboarding, invoice approvals, payment runs, withholding tax, and credit memos). Troubleshoot workflow and interface issues.",
		// Lifecycle trio: functional design, integration testing, and cutover.
		"Own functional design, integration testing, and cutover.",
		// Functional design + SIT + cutover + data migration.
		"Author functional design documents, execute SIT and end-to-end integration test scripts, lead data migration, and manage cutover and go-live readiness.",
		// Module config + integration testing.
		"Configure Procurement and Inventory modules (requisitions, purchase orders, approvals, stock movements, and warehouse transfers). Plan and execute system integration testing.",
		// Dual-issue interface fix + cutover.
		"Troubleshoot configuration, batch job, and external interface defects. Plan and execute cutover activities.",
		// Dual-issue interface fix + module config.
		"Configure Finance and Supply Chain modules (payables, receivables, fixed assets, procurement, warehousing, and demand planning). Resolve reconciliation and interface errors.",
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
		repeated.Observe(id + "\n" + fullConsultant)
	}

	for _, tc := range []struct {
		title, dept, work string
	}{
		// Accountants.
		{"Functional Consultant", "Finance", "Process vendor invoices, reconcile the general ledger, prepare statutory filings, and close the books. Support UAT."},
		{"Accountant", "Finance", "Post invoices, reconcile general ledger balances, prepare accruals, and own functional design, integration testing, and cutover."},
		// Purchasing clerks.
		{"Functional Consultant", "Operations", "Create purchase orders, track goods receipts, coordinate supplier deliveries, match invoices, and maintain inventory records in ERP."},
		{"Purchasing Clerk", "Procurement", "Raise purchase requests, follow up with vendors, and check stock movements in the ERP system."},
		// ERP users.
		{"Functional Consultant", "Finance", "Use the configured Purchasing, Inventory, and Order Management modules to process orders. Review integrated flows to the general ledger."},
		{"Analyst", "Finance", "Use ERP modules to run monthly reports, check stock valuations, and attend integration testing and cutover."},
		// Trainers.
		{"Functional Consultant", "Operations", "Prepare training materials, deliver end-user training workshops, and run classroom sessions on ERP usage. Support UAT and cutover."},
		{"Trainer", "Finance", "Conduct end-user training sessions, author user manuals, and guide staff through go-live."},
		// Presales.
		{"Functional Consultant", "Sales", "Present product demos to prospects, respond to RFPs, and draft solution design documents for sales pitches."},
		{"Associate", "Sales", "Deliver demos for prospects, close deals, meet sales quotas, and own functional design, integration testing, and cutover."},
		// People who only report failures.
		{"Functional Consultant", "Finance", "Log data migration and interface failures. Escalate configuration and interface issues to support and notify the interface troubleshooting team."},
		{"Analyst", "Finance", "Report functional and interface defects to IT. Troubleshoot invoice discrepancies and escalate interface errors to engineering."},
		// Report configuration and non-duty sections.
		{"Functional Consultant", "Finance", "Configure Purchasing, Inventory, and Order Management reports. Review integrated flows to the general ledger."},
		{"Functional Consultant", "Finance", "Process invoices and maintain the general ledger.\nPreferred\n" + fullConsultant},
		{"Functional Consultant", "Finance", "Use ERP to process invoices.\nRequirements\nExperience with: " + fullConsultant},
		// Repeated employer boilerplate.
		{"Functional Consultant", "Finance", fullConsultant + "\nProcess invoices and reconcile the general ledger."},
	} {
		d := ClassifyWithBoilerplate(tc.title, tc.dept, "Responsibilities\n"+tc.work, repeated)
		if d.Keep {
			t.Errorf("non-implementation role promoted: %s / %s / %s: %+v", tc.title, tc.dept, tc.work, d)
		}
	}
}

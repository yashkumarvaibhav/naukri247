package filter

import "testing"

func TestQuestionsNeverCountAsDuties(t *testing.T) {
	for _, tc := range []struct {
		title, dept, body string
		wantKeep          bool
		allowUnsure       bool
	}{
		{"Consultant", "Finance", "Responsibilities\nHow do I integrate Product X with our ERP system?", false, false},
		{"Analyst", "Finance", "Process vendor invoices.\nCan you integrate enterprise software with accounts payable?", false, false},
		{"Functional Consultant", "", "Maintain spreadsheets.\nWant to configure purchasing and inventory modules and troubleshoot interface errors?", true, true},
		{"Associate", "", "Does Acme implement and configure financial modules and integrate procurement with the general ledger?", true, true},
		{"Accountant", "", "Reconcile the general ledger.\nSuggested question: How do I build API integrations with Salesforce?", false, false},
		{"Sales Engineer", "Sales", "Present demos to prospects.\nCan you integrate APIs and deploy cloud software?", false, false},
		{"Analyst", "", "Ready to configure ERP modules? Maintain vendor records and coordinate meetings.", true, true},
	} {
		d := ClassifyWithBoilerplate(tc.title, tc.dept, tc.body, nil)
		if tc.wantKeep && tc.allowUnsure {
			if !d.Keep || !d.Unsure {
				t.Errorf("%s / %q: question promoted job: %+v", tc.title, tc.body, d)
			}
			continue
		}
		if d.Keep {
			t.Errorf("%s / %q: question accepted job: %+v", tc.title, tc.body, d)
		}
	}

	// Real descriptions with intro questions or chat-assistant engineering work stay accepted.
	for _, tc := range []struct {
		title, body string
	}{
		{"Analyst", "Ready to solve complex data problems? Responsibilities\nBuild SQL and Python data pipelines and run statistical analysis on portfolio datasets."},
		{"Software Engineer", "Responsibilities\nBuild a chat assistant using LLMs and REST APIs. Design suggested questions, search boxes, forms, and cookie consent banners for customers."},
		{"Analyst", "Responsibilities\nBuild a Q&A chat assistant that answers questions like 'How do I integrate the API?' using Python, SQL, and retrieval pipelines."},
	} {
		d := ClassifyWithBoilerplate(tc.title, "", tc.body, nil)
		if !d.Keep || d.Unsure {
			t.Errorf("%s / %q: real role lost: %+v", tc.title, tc.body, d)
		}
	}
}

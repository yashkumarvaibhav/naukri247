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

func TestStripQuestionsPreservesUnpunctuatedText(t *testing.T) {
	for _, tc := range []struct {
		in, want string
	}{
		{
			"Build backend APIs in Go Design database schemas Manage Kubernetes clusters Who can apply? Graduates",
			"Build backend APIs in Go Design database schemas Manage Kubernetes clusters Graduates",
		},
		{
			"Java Spring Boot Microservices Kubernetes AWS Docker Why join us? Health insurance",
			"Java Spring Boot Microservices Kubernetes AWS Docker Health insurance",
		},
		{
			"What you'll build Build Go APIs Design schemas Who can apply?",
			"What you'll build Build Go APIs Design schemas",
		},
		{
			"Build Go APIs and PostgreSQL services Why Join Acme? Flexible hours",
			"Build Go APIs and PostgreSQL services Flexible hours",
		},
		{
			"Build Go APIs Design schemas What's in it for you?",
			"Build Go APIs Design schemas",
		},
		{
			"Build Go APIs Design schemas Do you love distributed systems?",
			"Build Go APIs Design schemas",
		},
		{
			"Java Spring Boot Microservices Kubernetes AWS Docker Who are you? A builder",
			"Java Spring Boot Microservices Kubernetes AWS Docker A builder",
		},
		{
			"Process vendor invoices How do I integrate Product X with our ERP?",
			"Process vendor invoices",
		},
		{
			"Build Go APIs • Who can apply?",
			"Build Go APIs •",
		},
		{
			"Suggested question: How do I build API integrations with Salesforce?",
			"",
		},
		{
			"How do I integrate Product X with our ERP system?",
			"",
		},
		{
			// Unclear question start: keep the preceding text rather than deleting it.
			"Java Spring Boot Microservices Kubernetes AWS Docker unusual ending?",
			"Java Spring Boot Microservices Kubernetes AWS Docker unusual ending?",
		},
		{
			"Build backend APIs in Go Design database schemas deploy to production?",
			"Build backend APIs in Go Design database schemas deploy to production?",
		},
	} {
		if got := StripQuestions(tc.in); got != tc.want {
			t.Errorf("StripQuestions(%q)\n got: %q\nwant: %q", tc.in, got, tc.want)
		}
	}

	// Real ambiguous-title roles with no full stops before "Who can apply?" or
	// "Why join us?" must stay confidently kept instead of turning unsure.
	for _, tc := range []struct{ title, body string }{
		{"Analyst", "Java Spring Boot Microservices Kubernetes AWS Docker Who can apply? Engineers with 2 years experience"},
		{"Engineer", "Build backend APIs in Go Design database schemas Manage Kubernetes clusters Why join us? Great culture"},
		{"Specialist", "Configure purchasing and inventory Design integrated flows from goods receipt to the general ledger Troubleshoot interface errors Who can apply? Consultants"},
	} {
		d := ClassifyWithBoilerplate(tc.title, "", tc.body, nil)
		if !d.Keep || d.Unsure {
			t.Errorf("%s / %q: real role became unsure or dropped: %+v", tc.title, tc.body, d)
		}
	}
}

package filter

import (
	"reflect"
	"testing"
)

func TestMissingTitleFamilies(t *testing.T) {
	yes := []string{
		"Data Modeller", "Data Modeler", "Data Warehousing Lead", "SQL Server DBA", "Windows L1", "L2 Linux", "Network L2 Administrator",
		"Senior Analyst - Cyber Security", "IAM Sr. Analyst", "PAM L2", "Digital Forensic Analyst", "Identity and Access Management Consultant",
		"Transport Management System Technical Consultant", "Manufacturing Execution System Technical Lead", "Warehouse Management System Techno Functional Consultant",
		"Security Consultant - CyberArk", "Technical Consultant - Avaloq", "Go Developer", "C Programmer", "C Trainee", "API Developer", "Mobile App Developer",
		"Test Engineer - Hardware", "Hardware Verification Engineer", "FPGA Validation Engineer", "Design Verification Lead", "Silicon Validation Lead", "SoC Verification Engineer",
		"Research Scientist - ML", "Research Scientist, Computer Vision", "Research Engineer - AI/ML", "Technial Lead_Dot.Net", "Tehnical Specialist - Testing Services",
		"Software Development Intern", "Software Engineering Trainee", "Frontend Developer (Offshore)", "Cloud Administrator (Subcontractor)",
		"IAM Engineer", "CIAM Architect", "PAM Specialist", "Password Vault Administrator", "Digital Forensics Analyst", "Incident Response Lead", "SOC Analyst L2", "Cyber Sec Consultant", "CyberSecurity Engineer", "Identity & Access Management Specialist", "DFIR Analyst", "Cyber Threat Analyst",
		"Database Architect", "Data Base Engineer", "Data Modelling Lead", "Data Modeling Specialist", "Data Engineering Lead", "Fabric Architect", "ETL Consultant", "Data Warehouse Developer", "DWH Engineer", "Senior Manager - Platform Engineering", "Manager, Cloud Engineering", "Manager - Software Engineering", "Manager_Data_Engineering",
		"API Engineer", "Back End Developer", "Front-End Architect", "Mobile Developer", "Android Developer", "iOS Engineer", "Web Developer", "Dot Net Developer", "NodeJS Engineer", "AIML Engineer", "DotNet Trainee", "Fresher - Java", "Python Intern", "Software Internship", "Software Trainee", "C++ Fresher", "React.js Developer", "ASP.NET Developer",
		"OTM Technical Consultant", "T24 Technical Lead", "Temenos Techno Functional Consultant", "Flexcube Technical", "MES Technical Consultant", "Infor LN Techno-Functional", "B2B Integration Developer", "EDI Developer", "ESB Technical Specialist", "ERP Technical Consultant", "Finacle Technical Consultant", "SAP ABAP Developer", "Oracle EBS Technical Consultant",
		"Software TestEngineer", "Software Test Engineer", "Software Testing", "Selenium TestEngineer", "Test Complete Engineer", "TestComplete Architect", "Load Runner Tester", "API Test Engineer", "WebDriverIO Tester",
		"RFIC Design Engineer", "Mixed-Signal Engineer", "Silicon Validation Engineer", "Design Verification Engineer", "CAN Protocol Engineer", "LIN Engineer", "SPI Developer", "Hardware Test Engineer", "Hardware Development Engineer", "FPGA Engineer",
		"AI Research Scientist", "Research Engineer - Computer Vision", "Machine Learning Research Scientist", "Windows Administrator L1", "Linux Admin-L2", "Network Administrator", "Database Admin L2", "L1 Cloud Administrator", "Windows Server Administration L2",
		"Azure Architect - Subcontractor", "Java Developer Offshore", "Senior Engineer_Dot Net_Offshore", "Techincal Lead - App Development", "Techinical Specialist,Testing Services", "Techanical Lead_ETL", "Techncial Consultant-ERP", "Senior Associate Technology L2_NodeJS", "Backend Engineer - Offshore Subcontractor",
	}
	no := []string{
		"Physical Security Consultant", "Security Consultant", "Access Management Trainee", "Security Administration", "Access Management Consultant", "Industrial Security Consultant",
		"Forensic Medical Analyst", "Warehouse Management Executive", "Warehouse Management System Functional Consultant", "Manufacturing Execution Supervisor", "Manufacturing Engineer", "Hardware Sales Engineer", "Hardware Engineer - Plant Maintenance", "C Grade Operator",
		"Network Hospital L1", "L2 Customer Service", "Network Hospital Manager", "L1 Technical Support", "Cloud L1 Sales", "Windows Cleaner", "Linux Sales Trainee", "Fabric Production Lead", "Fabric Dyeing Engineer", "Fabric Sourcing Specialist",
		"Data Processing Lead", "Data Operations Manager", "Cloud Project Manager", "Delivery Lead - Platform Engineering", "Software Engineering Training Manager", "Technical Training Lead - Java", "Management Trainee - Software", "Engineering Manager", "Senior Manager, Technology", "Staff Engineer - Operations",
		"CAN Operator", "Control Panel Installation Engineer", "Service Technician - Mobile", "API Formulation Engineer", "IT Hardware Store Supervisor", "API Regulatory Lead", "Medical Device Verification Engineer", "Verification Lead", "Product Validation Lead", "Hardware Shop Engineer", "Phone Repair Engineer - Android",
		"Mobile Crane Operator", "API Sales Manager", "Fabric Merchandiser", "Hardware Store Executive", "CAN Seaming Technician", "Network Hospital Executive", "Validation Engineer - Pharma", "Data Entry Admin", "Platform Supervisor",
		"Mobile Crane Engineer", "API Production Engineer", "Fabric Quality Engineer", "Hardware Store Manager", "CAN Seaming Engineer", "Network Hospital Administrator", "Pharma Validation Engineer", "Data-Entry Administrator", "Platform Operations Engineer",
		"Mobile Tower Engineer", "Mobile Maintenance Engineer", "Mobile Service Engineer", "API Manufacturing Engineer", "Process Engineer - API", "API Plant Technical Lead", "Web Content Developer", "Fabric Designer", "Fabric Engineer - Textiles", "CAN Packaging Engineer", "Hospital Network Admin", "Network Sales Engineer", "Windows Installation Technician", "Windows and Doors Engineer", "Cloud Kitchen Manager", "Cloud Kitchen Engineer",
		"Verification Engineer - KYC", "Document Verification Engineer", "Validation Engineer", "Mechanical Design Verification Engineer", "Electrical Installation Engineer", "Plant Automation Engineer", "Hardware Assembly Engineer", "Hardware Maintenance Engineer", "Hardware Store Engineer", "Solar Hardware Test Engineer", "Warehouse Supervisor", "Warehouse Engineer", "Warehouse Manager", "Manager - Data Entry", "Manager Platform", "Data Engineering Project Manager", "Software Engineering Delivery Manager", "Cloud Engineering Program Manager", "Senior Manager - Sales Engineering", "Software Engineering Manager - Operations", "IT Project Manager - IAM",
		"SOC Security Guard", "Security Officer", "Forensic Accountant", "Fraud Incident Analyst", "Incident Manager", "PAM", "SOC", "CIAM", "Windows", "Database", "Software", "Android", "Fabric", "API", "CAN", "Software Sales Intern", "Java Training Intern", "Content Writer - Software", "Mechanical Engineering Trainee", "Data Entry Trainee", "Platform Intern", "Research Scientist", "Research Engineer", "AI Sales Manager", "Computer Vision Trainer",
		"OTM Functional Consultant", "ERP Business Analyst", "Functional Consultant - T24", "Finacle Project Manager", "MES Plant Engineer", "SAP Functional & Technical Consultant", "EDI Operations Lead", "Oracle Delivery Manager", "Offshore", "Subcontractor", "Testing Services Subcontractor", "Engineer Offshore", "Java - Subcontractor", "Technical Lead - Offshore", "Technical Lead", "Staff Engineer", "Senior Engineer", "Business Analyst - Software", "RCM Coder", "Coder - Professional", "Medical Coding Specialist", "Automation Engineer", "Electrical Automation Engineer", "Fibre Engineer", "MIS Administrator", "Data Entry Admin L2", "Fabric Merchandising Lead", "Tower Maintenance Engineer",
	}
	for _, group := range []struct {
		titles []string
		want   bool
	}{{yes, true}, {no, false}} {
		if len(group.titles) < 60 {
			t.Fatal("too few cases")
		}
		for _, title := range group.titles {
			if got := missingTitleRole(title, ""); (got != "") != group.want {
				t.Errorf("%s: got %q want match %t", title, got, group.want)
			}
			for _, body := range []string{"", "Responsibilities\nProcess invoices and reconcile the general ledger."} {
				before := classify(title, "", body, nil, true)
				got := ClassifyWithBoilerplate(title, "", body, nil)
				if body == "" && before.Keep && before.Unsure && group.want {
					if got.Reason != MissingTitleReason || got.Unsure || !got.Keep {
						t.Errorf("missed %s", title)
					}
				} else if !reflect.DeepEqual(before, got) {
					t.Errorf("changed ordinary decision for %s", title)
				}
			}
		}
	}
}

func TestMissingEngineeringDepartment(t *testing.T) {
	for _, tc := range []struct {
		title, dept string
		want        bool
	}{
		{"Senior Engineer, Search", "Engineering", true}, {"Senior Engineer - Search", "Sales", false},
		{"Senior Engineer - Search", "Software Engineering", true}, {"Staff Engineer", "Engineering", false},
		{"Senior Engineer, Recommendations", "Engineering", true}, {"Senior Engineer, Production", "Engineering", false},
		{"Senior Engineer, Search", "Mechanical Engineering", false}, {"Platform Supervisor", "Engineering", false},
	} {
		if got := missingTitleRole(tc.title, tc.dept); (got != "") != tc.want {
			t.Errorf("%s / %s: %s", tc.title, tc.dept, got)
		}
	}
}

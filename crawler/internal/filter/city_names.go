package filter

import (
	"regexp"
	"strings"
)

// These names enrich a kept posting only. Feeding them to findCities or
// IndiaCity would change list triage, foreign-worksite checks and work mode.
var displayCities = []struct {
	name, city, state string
}{
	{"ahmadabad city", "Ahmedabad", ""},
	{"ahmadabad", "Ahmedabad", ""},
	{"ahnedabad", "Ahmedabad", ""},
	{"benguluru", "Bengaluru", ""},
	{"bangaluru", "Bengaluru", ""},
	{"banglorenorth", "Bengaluru", ""},
	{"hyderbad", "Hyderabad", ""},
	{"hydrabad", "Hyderabad", ""},
	{"bhubaneshwar", "Bhubaneswar", ""},
	{"sahibzada ajit singh nagar", "Mohali", ""},
	{"sas nagar", "Mohali", "punjab"},
	{"trivendrum", "Thiruvananthapuram", ""},
	{"chhatrapati sambhajinagar", "Aurangabad", ""},
	{"andheri", "Mumbai", ""},
	{"goregaon west", "Mumbai", ""},
	{"malad west", "Mumbai", ""},
	{"jogeshwari", "Mumbai", ""},
	{"kandivali", "Mumbai", ""},
	{"dadar", "Mumbai", "maharashtra"},
	{"matunga", "Mumbai", ""},
	{"kondapur", "Hyderabad", ""},
	{"somajiguda", "Hyderabad", ""},
	{"shaikpet", "Hyderabad", ""},
	{"serilingampally", "Hyderabad", ""},
	{"seri lingampally", "Hyderabad", ""},
	{"madhapur", "Hyderabad", "telangana"},
	{"saidapet", "Chennai", ""},
	{"royapettah", "Chennai", ""},
	{"perambur", "Chennai", ""},
	{"purasawalkam", "Chennai", ""},
	{"taramani", "Chennai", ""},
	{"maneja", "Vadodara", "gujarat"},
	{"erandwane", "Pune", ""},
	{"joka", "Kolkata", "west bengal"},
	{"beleghata", "Kolkata", ""},
	{"kharghar", "Navi Mumbai", ""},
	{"gwalior", "Gwalior", ""},
	{"ujjain", "Ujjain", ""},
	{"thrissur", "Thrissur", ""},
	{"alappuzha", "Alappuzha", ""},
	{"valsad", "Valsad", ""},
	{"vapi", "Vapi", "gujarat"},
	{"bhuj", "Bhuj", "gujarat"},
	{"mundra", "Mundra", ""},
	{"jodhpur", "Jodhpur", ""},
	{"jammu", "Jammu", ""},
	{"zirakpur", "Zirakpur", ""},
	{"pollachi", "Pollachi", ""},
	{"salem", "Salem", "tamil nadu"},
	{"sirkazhi", "Sirkazhi", ""},
	{"perinthalmanna", "Perinthalmanna", ""},
	{"ameenpur", "Ameenpur", "telangana"},
	{"pardi", "Pardi", "gujarat"},
	{"maheshwaram", "Maheshwaram", "telangana"},
	{"raigarh", "Raigarh", "chhattisgarh"},
	{"shirwal", "Shirwal", "maharashtra"},
	{"ernakulam", "Ernakulam", "kerala"},
	{"ratnagiri", "Ratnagiri", ""},
	{"sulthan bathery", "Sulthan Bathery", ""},
	{"koraput", "Koraput", ""},
	{"samastipur", "Samastipur", ""},
	{"khavda", "Khavda", "gujarat"},
	{"jhagadia", "Jhagadia", ""},
	{"savli", "Savli", "gujarat"},
	{"vasai-virar", "Vasai-Virar", ""},
	{"pimpri-chinchwad", "Pimpri-Chinchwad", ""},
	{"panvel", "Panvel", ""},
	{"baramati", "Baramati", ""},
	{"talegaon dabhade", "Talegaon Dabhade", ""},
	{"jalgaon", "Jalgaon", "maharashtra"},
	{"sinnar", "Sinnar", "maharashtra"},
	{"rohad", "Rohad", "haryana"},
	{"kannur", "Kannur", ""},
	{"pantnagar", "Pantnagar", ""},
	{"margao", "Margao", ""},
	{"koratty", "Koratty", ""},
	{"kollam", "Kollam", ""},
	{"jalandhar", "Jalandhar", ""},
	{"hosapete", "Hosapete", ""},
	{"karimnagar", "Karimnagar", ""},
	{"devanahalli", "Devanahalli", ""},
	{"new town", "New Town", "west bengal"},
	{"anantapur", "Anantapur", ""},
	{"ambernath", "Ambernath", ""},
	{"amalapuram", "Amalapuram", ""},
	{"nandyal", "Nandyal", ""},
	{"dhubri", "Dhubri", "assam"},
	{"laksar", "Laksar", ""},
	{"phaltan", "Phaltan", ""},
	{"shillong", "Shillong", ""},
	{"bhavnagar", "Bhavnagar", ""},
	{"jabalpur", "Jabalpur", ""},
	{"satara", "Satara", "maharashtra"},
	{"udaipur", "Udaipur", "rajasthan"},
	{"anand", "Anand", "gujarat"},
	{"amaravathi", "Amaravati", "andhra pradesh"},
	{"amaravati", "Amaravati", "andhra pradesh"},
	{"karnal", "Karnal", ""},
	{"kalyan", "Kalyan", "maharashtra"},
	{"ammapettai", "Ammapettai", "tamil nadu"},
	{"bhim", "Bhim", "rajasthan"},
	{"zaheerabad", "Zaheerabad", ""},
	{"godda", "Godda", "jharkhand"},
	{"korba", "Korba", "chhattisgarh"},
	{"tamnar", "Tamnar", "chhattisgarh"},
	{"robertsganj", "Robertsganj", ""},
	{"ambikapur", "Ambikapur", "chhattisgarh"},
	{"kheda", "Kheda", "gujarat"},
	{"meerut", "Meerut", ""},
	{"dhamara", "Dhamara", "odisha"},
	{"gangadhara nellore", "Gangadhara Nellore", ""},
	{"chittaurgarh", "Chittorgarh", ""},
	{"chittorgarh", "Chittorgarh", ""},
	{"bhilwara", "Bhilwara", ""},
}

var stateCodes = map[string]string{
	"kerala":  "kl",
	"gujarat": "gj", "telangana": "tg", "punjab": "pb", "maharashtra": "mh",
	"tamil nadu": "tn", "west bengal": "wb", "chhattisgarh": "cg", "haryana": "hr",
	"rajasthan": "rj", "assam": "as", "andhra pradesh": "ap", "jharkhand": "jh", "odisha": "od",
}

var territory = regexp.MustCompile(`\bjammu\s+(?:and|&)\s+kashmir\b`)
var placeSuffix = regexp.MustCompile(`^\s+(?:road|rd|street|st|district|highway|lane|avenue|pvt|ltd|limited|technologies)\b`)

func addDisplayCities(cities []string, loc Loc) []string {
	country := canonicalCountry(loc.Country)
	if country != "IN" && strings.TrimSpace(loc.Country) != "" {
		return cities
	}
	low := placeText(loc)
	if hasForeignPlace(low) || len(findCountries(low)) != 0 || excludesIndia.MatchString(normalizePlace(low)) {
		return cities
	}
	words := normalizePlace(low)
	if country != "IN" && !containsTerm(words, "india") && !containsTerm(words, "bharat") &&
		!stateIndia(low) && !safeTownState.MatchString(low) && !strings.HasSuffix(words, " in") {
		return cities
	}
	low = territory.ReplaceAllString(low, " ")
	for _, a := range displayCities {
		if !containsTerm(low, a.name) {
			continue
		}
		if a.state != "" && !containsTerm(words, a.state) && !containsTerm(words, stateCodes[a.state]) {
			continue
		}
		_, tail, _ := strings.Cut(low, a.name)
		if !placeSuffix.MatchString(tail) {
			cities = appendUniq(cities, a.city)
		}
	}
	return cities
}

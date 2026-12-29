package filter

import (
	"regexp"
	"strings"
)

// Match whole scope statements. After removing workplace wording and punctuation,
// any remaining qualifier must be accounted for, even an unfamiliar place name.
var scopeWords = regexp.MustCompile(`[^a-z0-9\p{L}]+`)
var remoteLabel = regexp.MustCompile(`\b(?:home[- ]based|(?:fully |100 |work )?remote(?:ly)?(?: work)?|work from home|wfh)\b`)
var worldToken = regexp.MustCompile(`^(?:anywhere|worldwide|world|wide|global|globally)$`)
var worldLabel = regexp.MustCompile(`^(?:(?:(?:work|working) )?(?:from )?anywhere(?: (?:in |around |across |on )?(?:the )?(?:whole )?(?:world|globe|earth))?|` +
	`worldwide|world wide|globally|(?:the )?world|global|(?:work )?(?:from )?(?:around|across) the world)$`)
var scopeMarker = regexp.MustCompile(`\b(?:anywhere|worldwide|world wide|world|global|globally)\b`)
var addressWord = regexp.MustCompile(`\b(?:building|campus|office|park|plaza|road|street|avenue|towers?|boulevard|centre|center)\b`)
var excludesIndia = regexp.MustCompile(`\b(?:except(?: for)?|excluding|outside(?: of)?|not in|not available in) india\b`)
var asiaRegion = regexp.MustCompile(`\b(?:apac|asia(?: pacific)?)\b`)
var narrowerAsia = regexp.MustCompile(`\b(?:central|east|eastern|north|northern|south[ -]?east|south[ -]?eastern|west|western|south ?west) asia\b`)

func normalizePlace(low string) string {
	return strings.Join(strings.Fields(scopeWords.ReplaceAllString(low, " ")), " ")
}

func worldwide(low string) bool {
	words := remoteLabel.ReplaceAllString(normalizePlace(low), " ")
	var collapsed []string
	for _, field := range strings.Fields(words) {
		if len(collapsed) > 0 && worldToken.MatchString(field) && collapsed[len(collapsed)-1] == field {
			continue
		}
		collapsed = append(collapsed, field)
	}
	return worldLabel.MatchString(strings.Join(collapsed, " "))
}

func hasForeignPlace(low string) bool {
	return foreignPlace.MatchString(normalizePlace(low))
}

// Place-only vocabulary. Keep it separate from the title and description rules.
// These names block an employer fallback without guessing a country code.
var foreignPlace = regexp.MustCompile(`\b(?:` +
	`europe|emea|latam|americas?|africa|oceania|middle east|caribbean|anz|gcc|dach|nordics|eu|` +
	`russia|belarus|estonia|latvia|lithuania|bulgaria|croatia|serbia|slovakia|slovenia|iceland|luxembourg|malta|cyprus|türkiye|wales|` +
	`peru|uruguay|venezuela|ecuador|costa rica|panama|morocco|ghana|uganda|ethiopia|tunisia|algeria|rwanda|mauritius|` +
	`oman|kuwait|bahrain|jordan|lebanon|iran|iraq|kazakhstan|cambodia|myanmar|bhutan|maldives|afghanistan|` +
	`london|manchester|birmingham|edinburgh|glasgow|bristol|leeds|cambridge|oxford|belfast|dublin|cork|` +
	`paris|lyon|berlin|munich|frankfurt|hamburg|cologne|amsterdam|rotterdam|brussels|madrid|barcelona|lisbon|porto|` +
	`rome|milan|zurich|zürich|geneva|vienna|prague|warsaw|krakow|kraków|wroclaw|budapest|bucharest|athens|istanbul|moscow|` +
	`stockholm|copenhagen|oslo|helsinki|dubai|abu dhabi|sharjah|riyadh|jeddah|doha|muscat|tel aviv|cairo|nairobi|lagos|cape town|johannesburg|` +
	`sydney|melbourne|brisbane|perth|adelaide|auckland|wellington|new south wales|victoria|queensland|` +
	`tokyo|osaka|seoul|taipei|beijing|shanghai|shenzhen|guangzhou|bangkok|jakarta|manila|kuala lumpur|hanoi|ho chi minh city|dhaka|lahore|karachi|islamabad|colombo|kathmandu|` +
	`toronto|vancouver|montreal|montréal|ottawa|calgary|waterloo|ontario|quebec|alberta|british columbia|s[aã]o paulo|rio de janeiro|buenos aires|bogot[aá]|` +
	`mexico city|guadalajara|monterrey|quer[eé]taro|puebla|tijuana|le[oó]n|ju[aá]rez|m[eé]rida|canc[uú]n|` +
	`alabama|alaska|arizona|arkansas|california|colorado|connecticut|delaware|florida|georgia|hawaii|idaho|illinois|indiana|iowa|kansas|kentucky|louisiana|maine|maryland|` +
	`massachusetts|michigan|minnesota|mississippi|missouri|montana|nebraska|nevada|new hampshire|new jersey|new mexico|new york|north carolina|north dakota|ohio|oklahoma|oregon|` +
	`pennsylvania|rhode island|south carolina|south dakota|tennessee|texas|utah|vermont|virginia|washington|wisconsin|wyoming|` +
	`nyc|san francisco|bay area|san jose|santa clara|sunnyvale|mountain view|palo alto|los angeles|san diego|irvine|seattle|bellevue|redmond|portland|austin|dallas|houston|` +
	`chicago|atlanta|denver|phoenix|boston|miami|orlando|philadelphia|pittsburgh|raleigh|charlotte|detroit|minneapolis|jersey city|baltimore|san antonio|tampa|las vegas|` +
	`cupertino|plano|redwood city|menlo park|foster city|santa monica|culver city|boulder|durham|reston|herndon|mclean|bethesda` +
	`)\b`)

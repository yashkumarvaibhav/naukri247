package filter

// RulesVersion marks the rules used for a complete board list. Bump it whenever
// location or relevance changes should re-evaluate stored listings.
// Version 10 rereads unchanged career pages for new text, city and title rules.
// Version 11 refreshes structured country evidence.
const RulesVersion = "11"

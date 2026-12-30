package filter

// RulesVersion marks the rules used for a complete board list. Bump it whenever
// location or relevance changes should re-evaluate stored listings.
// Version 9 rechecks v8 place marks because city names and listing rules change results.
const RulesVersion = "9"

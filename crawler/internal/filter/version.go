package filter

// RulesVersion marks the rules used for a complete board list. Bump it whenever
// location or relevance changes should re-evaluate stored listings.
// Version 10 rereads unchanged career pages for new text, city and title rules.
// Version 11 refreshes structured country evidence.
// Version 12 refreshes closing evidence, reserved assignments and stored
// description formatting.
// Version 13 refreshes the posting day from a clear label in job text,
// Freshteam links and the city from the NTT DATA invitation.
// Version 14 rereads labelled career panels and inactive lists.
// Version 15 rereads career locations, dialog experience and short descriptions.
const RulesVersion = "15"

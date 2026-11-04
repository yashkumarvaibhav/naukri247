// Package version is the crawler release stamped into the user agent.
package version

// Version is the crawler release. The user agent must stay honest and stable.
const Version = "0.1"

// UserAgent identifies every request this program makes.
const UserAgent = "naukri247-bot/" + Version + " (+https://naukri247.tech/bot)"

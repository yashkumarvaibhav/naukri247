package jobtext

import (
	"regexp"
	"strings"
)

// These signals classify individual lines inside a confirmed cut. They do
// not establish a boundary or justify removing surrounding text.
var (
	dutyStart    = regexp.MustCompile(`(?i)^(?:you (?:will|shall)|responsible for|build|maintain|design|develop|implement|test|manage|ensure|support|create|review|validate)\b`)
	fileOrAnswer = regexp.MustCompile(`(?i)\b(?:[0-9]+(?:[.,][0-9]+)?\s*(?:kb|mb|gb|kib|mib|characters?|chars?|words?|pages?|files?)|` +
		`(?:allowed|accepted|supported|permitted|required) (?:file )?(?:types?|formats?)|(?:file|attachment) size|` +
		`(?:pdf|docx?|odt|rtf|word) (?:only|format|up to)|only (?:pdf|docx?|odt|rtf|word)|` +
		`(?:upload|attach|resume|résumé|cv|file|cover letter)\b.{0,60}\b(?:pdf|docx?|odt|rtf|word)|` +
		`(?:pdf|docx?|rtf|odt)\s*(?:,|/|or|and)\s*\.?(?:pdf|docx?|rtf|odt|word))\b`)
	consent = regexp.MustCompile(`(?i)^[^a-z0-9]*(?:(?:i|you) (?:have read (?:and )?|hereby )?(?:agree|consent|authori[sz]e|acknowledge|confirm|accept|certify)\b|` +
		`by (?:using|submitting|sending|completing|signing|clicking) (?:this |your |the )?(?:form|application|resume|cv|submit|apply)\b|by applying\b.*\b(?:agree|consent|acknowledge|accept|authori[sz]e|confirm)\b)`)
	instruction = regexp.MustCompile(`(?i)^(?:please |kindly )?(?:apply (?:online )?(?:by|before|until|via|through|using|at|on|to)|apply here: +https?|` +
		`application (?:link|url)|(?:email )?subject(?: line)?(?: *[:–-] *| +)[a-z]+|` +
		`(?:send|mail|email|share|submit|upload) (?:your |a )?(?:cv|resume|application|portfolio) (?:to|at|by)|` +
		`to apply (?:use|visit|click|follow|send|email|submit)|applications? (?:close|must|should|are due|will be accepted)|` +
		`closing (?:date|day)|deadline|last date|send (?:to|by)|submit (?:by|before|via|to)|` +
		`(?:use|follow) the link|bring the original|keep .*references|do not include|only signed copies|` +
		`(?:attach|send|include|provide|share|enclose|submit|upload|email) (?:[^.!?]+ )?(?:writing samples?|links? to your work|references?|a short note)|` +
		`(?:attach |send |include |provide |submit |upload |email )?(?:your |a )?(?:cv|resume|portfolio|application|cover letter) (?:to|via|by|before|at|with|through|if)|` +
		`(?:please|you (?:may|can|must|should)) (?:submit|attach|send|upload|include|provide) (?:your |a |the )?(?:application|resume|cv|file|portfolio|cover letter|documents?|samples?|references?))\b`)
	cookie = regexp.MustCompile(`(?i)\b(?:cookies?|tracking technologies|on your device|newsletter|subscribe|share (?:this )?job)\b`)
)

// ApplicantInstruction is also used before skill tokenization so that
// document formats and tools mentioned in application instructions do not
// become qualifications. Leave ordinary duty sentences available to skills.
func ApplicantInstruction(line string) bool {
	if cookie.MatchString(line) || dutyStart.MatchString(line) {
		return false
	}
	if consent.MatchString(line) || instruction.MatchString(line) || fileOrAnswer.MatchString(line) {
		return true
	}
	normalized := label(line)
	if normalized == "click to upload or drag & drop" {
		return false
	}
	return constraint.MatchString(normalized) && !strings.HasSuffix(normalized, "(optional)") && !strings.HasSuffix(normalized, "(required)")
}

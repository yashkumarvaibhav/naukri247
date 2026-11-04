package tech.naukri247.api.service;

import org.apache.pdfbox.Loader;
import org.apache.pdfbox.pdmodel.PDDocument;
import org.apache.pdfbox.text.PDFTextStripper;
import org.apache.poi.xwpf.extractor.XWPFWordExtractor;
import org.apache.poi.xwpf.usermodel.XWPFDocument;
import org.springframework.stereotype.Service;
import org.springframework.web.multipart.MultipartFile;
import tech.naukri247.api.dto.ProfileDto;

import java.io.ByteArrayInputStream;
import java.io.InputStream;
import java.math.BigDecimal;
import java.time.LocalDate;
import java.util.*;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

@Service
public class ResumeParserService {

    private final SkillCatalogService skillCatalogService;

    public record ParsedResumeDraft(
            ProfileDto draftProfile,
            Map<String, String> sectionStatuses, // "FOUND", "CHECK_THIS", "EMPTY"
            String message,
            int filledSectionsCount,
            int totalSectionsCount,
            String filename,
            long fileSize,
            int recognizedSkillsCount
    ) {}

    public static class ResumeParseException extends RuntimeException {
        public ResumeParseException(String message) {
            super(message);
        }
    }

    private static final Pattern EMAIL_PATTERN = Pattern.compile("(?i)[a-z0-9._%+-]+@[a-z0-9.-]+\\.[a-z]{2,}");
    private static final Pattern PHONE_PATTERN = Pattern.compile("(?:\\+91[-.\\s]?)?[6-9]\\d{9}");
    private static final Pattern GITHUB_PATTERN = Pattern.compile("(?i)(?:https?://)?github\\.com/([a-zA-Z0-9_-]+)");
    private static final Pattern LINKEDIN_PATTERN = Pattern.compile("(?i)(?:https?://)?(?:[a-z]{2,3}\\.)?linkedin\\.com/in/([a-zA-Z0-9_-]+)");
    private static final Pattern LEETCODE_PATTERN = Pattern.compile("(?i)(?:https?://)?leetcode\\.com/(?:u/)?([a-zA-Z0-9_-]+)");
    private static final Pattern CODEFORCES_PATTERN = Pattern.compile("(?i)(?:https?://)?codeforces\\.com/profile/([a-zA-Z0-9_-]+)");
    private static final Pattern CGPA_PATTERN = Pattern.compile("(?i)(?:cgpa|gpa|score)[:\\s]*([0-9]+(?:\\.[0-9]+)?)\\s*(?:/\\s*10)?|(?:[0-9]+(?:\\.[0-9]+)?)\\s*/\\s*10");
    private static final Pattern PERCENT_PATTERN = Pattern.compile("([0-9]{2}(?:\\.[0-9]+)?)\\s*%(?!\\d)");
    private static final Pattern YEAR_RANGE_PATTERN = Pattern.compile("\\b(20[0-2][0-9]|199[0-9])\\s*[-–—to]+\\s*(20[0-2][0-9]|present|current)\\b", Pattern.CASE_INSENSITIVE);

    public ResumeParserService(SkillCatalogService skillCatalogService) {
        this.skillCatalogService = skillCatalogService;
    }

    public ParsedResumeDraft parse(MultipartFile file) {
        if (file == null || file.isEmpty()) {
            throw new ResumeParseException("We can read PDF or Word (.docx) files. Please upload one of those, or fill your profile by hand.");
        }

        // 1. Size check: <= 2 MB (PR-3, PR-4)
        if (file.getSize() > 2 * 1024 * 1024) {
            throw new ResumeParseException("That file is over 2 MB. Try exporting a smaller PDF, or fill your profile by hand.");
        }

        String originalFilename = file.getOriginalFilename() != null ? file.getOriginalFilename() : "resume";
        String lowerName = originalFilename.toLowerCase();
        String text;

        if (lowerName.endsWith(".pdf") || "application/pdf".equals(file.getContentType())) {
            text = extractPdfText(file);
        } else if (lowerName.endsWith(".docx") || lowerName.endsWith(".doc") ||
                "application/vnd.openxmlformats-officedocument.wordprocessingml.document".equals(file.getContentType())) {
            text = extractDocxText(file);
        } else {
            throw new ResumeParseException("We can read PDF or Word (.docx) files. Please upload one of those, or fill your profile by hand.");
        }

        // 2. Scanned / image-only check: empty or < 50 characters (PR-4)
        if (text == null || text.trim().length() < 50) {
            throw new ResumeParseException("This looks like a scanned image — there's no text we can read. Upload a PDF exported from Word/Docs/LaTeX, or fill your profile by hand.");
        }

        return buildDraftProfile(text, originalFilename, file.getSize());
    }

    private String extractPdfText(MultipartFile file) {
        try (InputStream is = file.getInputStream()) {
            byte[] bytes = is.readAllBytes();
            try (PDDocument document = Loader.loadPDF(bytes)) {
                if (document.isEncrypted()) {
                    throw new ResumeParseException("This PDF is password-protected, so we can't read it. Upload an unlocked copy or fill your profile by hand.");
                }
                PDFTextStripper stripper = new PDFTextStripper();
                stripper.setSortByPosition(true);
                return stripper.getText(document);
            }
        } catch (ResumeParseException e) {
            throw e;
        } catch (Exception e) {
            throw new ResumeParseException("We can read PDF or Word (.docx) files. Please upload one of those, or fill your profile by hand.");
        }
    }

    private String extractDocxText(MultipartFile file) {
        try (InputStream is = file.getInputStream()) {
            try (XWPFDocument document = new XWPFDocument(is)) {
                try (XWPFWordExtractor extractor = new XWPFWordExtractor(document)) {
                    return extractor.getText();
                }
            }
        } catch (Exception e) {
            throw new ResumeParseException("We can read PDF or Word (.docx) files. Please upload one of those, or fill your profile by hand.");
        }
    }

    private ParsedResumeDraft buildDraftProfile(String text, String filename, long fileSize) {
        List<String> rawLines = Arrays.stream(text.split("\r?\n"))
                .map(String::trim)
                .filter(l -> !l.isBlank())
                .toList();

        Map<String, List<String>> sections = segmentSections(rawLines);

        ProfileDto profile = new ProfileDto();

        // 1. Basics
        parseBasics(rawLines, sections.get("header"), profile);

        // 2. Education
        List<ProfileDto.EducationDto> educationList = parseEducation(sections.get("education"));
        profile.setEducation(educationList);

        // 3. Experience
        List<ProfileDto.ExperienceDto> experienceList = parseExperience(sections.get("experience"));
        profile.setExperience(experienceList);

        // Compute YOE (PR-2)
        BigDecimal computedYoe = calculateYoe(experienceList);
        profile.setYearsOfExperience(computedYoe);

        // 4. Projects
        List<ProfileDto.ProjectDto> projectList = parseProjects(sections.get("projects"));
        profile.setProjects(projectList);

        // 5. Skills
        List<ProfileDto.SkillDto> skillList = parseSkills(text, sections.get("skills"));
        profile.setSkills(skillList);

        // 6. Achievements
        List<ProfileDto.AchievementDto> achievementList = parseAchievements(sections.get("achievements"));
        profile.setAchievements(achievementList);

        // 7. Certifications
        List<ProfileDto.CertificationDto> certificationList = parseCertifications(sections.get("certifications"));
        profile.setCertifications(certificationList);

        // 8. Work Preferences (starts empty for user review, PR-1)
        ProfileDto.PreferencesDto preferences = new ProfileDto.PreferencesDto();
        profile.setPreferences(preferences);

        // Section status assessment (U-8: Found, Check this, Empty)
        Map<String, String> statuses = new LinkedHashMap<>();
        statuses.put("Basics", profile.getFullName() != null && !profile.getFullName().isBlank() ? "Found" : "Empty");
        statuses.put("Education", !educationList.isEmpty() ? "Found" : "Empty");

        if (!experienceList.isEmpty()) {
            boolean hasInternship = experienceList.stream().anyMatch(e -> "internship".equalsIgnoreCase(e.getJobType()));
            statuses.put("Experience", hasInternship ? "Check this" : "Found");
        } else {
            statuses.put("Experience", "Empty");
        }

        statuses.put("Projects", !projectList.isEmpty() ? "Found" : "Empty");
        statuses.put("Skills", !skillList.isEmpty() ? "Found" : "Empty");
        statuses.put("Achievements", !achievementList.isEmpty() ? "Found" : "Empty");
        statuses.put("Certifications", !certificationList.isEmpty() ? "Found" : "Empty");
        statuses.put("Work preferences", "Empty");

        int filledCount = (int) statuses.values().stream().filter(s -> !"Empty".equals(s)).count();
        int totalSections = 8;

        String message;
        if (filledCount >= 3) {
            message = "We filled " + filledCount + " of " + totalSections + " sections. The ones marked Empty need your help.";
        } else {
            message = "We read the file but couldn't find clear sections. We've filled what we could — please check the empty parts.";
        }

        return new ParsedResumeDraft(
                profile,
                statuses,
                message,
                filledCount,
                totalSections,
                filename,
                fileSize,
                skillList.size()
        );
    }

    private Map<String, List<String>> segmentSections(List<String> lines) {
        Map<String, List<String>> sections = new HashMap<>();
        sections.put("header", new ArrayList<>());
        sections.put("education", new ArrayList<>());
        sections.put("experience", new ArrayList<>());
        sections.put("projects", new ArrayList<>());
        sections.put("skills", new ArrayList<>());
        sections.put("achievements", new ArrayList<>());
        sections.put("certifications", new ArrayList<>());
        sections.put("publications", new ArrayList<>());

        String currentSection = "header";

        for (int i = 0; i < lines.size(); i++) {
            String line = lines.get(i);
            String lower = line.toLowerCase();

            // Detect section headers
            if (isHeader(line)) {
                if (lower.contains("education") || lower.contains("academic")) {
                    currentSection = "education";
                    continue;
                } else if (lower.contains("experience") || lower.contains("employment") || lower.contains("internship") || lower.contains("work history")) {
                    currentSection = "experience";
                    continue;
                } else if (lower.contains("project")) {
                    currentSection = "projects";
                    continue;
                } else if (lower.contains("skill") || lower.contains("technolog") || lower.contains("expertise")) {
                    currentSection = "skills";
                    continue;
                } else if (lower.contains("achievement") || lower.contains("award") || lower.contains("honor")) {
                    currentSection = "achievements";
                    continue;
                } else if (lower.contains("certificat") || lower.contains("license") || lower.contains("courses")) {
                    currentSection = "certifications";
                    continue;
                } else if (lower.contains("publication")) {
                    currentSection = "publications";
                    continue;
                }
            }

            sections.get(currentSection).add(line);
        }

        return sections;
    }

    private boolean isHeader(String line) {
        if (line.length() > 40) return false;
        String clean = line.replaceAll("[^a-zA-Z\\s]", "").trim();
        String lower = clean.toLowerCase();
        return lower.matches("^(education|academics|experience|work experience|employment|internships|projects|key projects|skills|technical skills|technologies|tools|achievements|awards|honors|certifications|publications)$");
    }

    private void parseBasics(List<String> allLines, List<String> headerLines, ProfileDto profile) {
        // Find name: first non-empty line of header
        List<String> pool = headerLines.isEmpty() ? allLines : headerLines;
        if (!pool.isEmpty()) {
            String firstLine = pool.get(0);
            if (!firstLine.contains("@") && firstLine.length() < 50) {
                profile.setFullName(firstLine);
            }
            if (pool.size() > 1) {
                String second = pool.get(1);
                if (!second.contains("@") && !second.contains("http") && second.length() < 70) {
                    profile.setHeadline(second);
                }
            }
        }

        // Scan all text for contact info
        for (String line : allLines) {
            Matcher emailM = EMAIL_PATTERN.matcher(line);
            if (emailM.find() && profile.getContactEmail() == null) {
                profile.setContactEmail(emailM.group());
            }

            Matcher phoneM = PHONE_PATTERN.matcher(line);
            if (phoneM.find() && profile.getPhone() == null) {
                profile.setPhone(phoneM.group());
            }

            Matcher ghM = GITHUB_PATTERN.matcher(line);
            if (ghM.find() && profile.getGithubUrl() == null) {
                profile.setGithubUrl("https://github.com/" + ghM.group(1));
            }

            Matcher liM = LINKEDIN_PATTERN.matcher(line);
            if (liM.find() && profile.getLinkedinUrl() == null) {
                profile.setLinkedinUrl("https://linkedin.com/in/" + liM.group(1));
            }

            Matcher lcM = LEETCODE_PATTERN.matcher(line);
            if (lcM.find() && profile.getLeetcodeUrl() == null) {
                profile.setLeetcodeUrl("https://leetcode.com/" + lcM.group(1));
            }

            Matcher cfM = CODEFORCES_PATTERN.matcher(line);
            if (cfM.find() && profile.getCodeforcesUrl() == null) {
                profile.setCodeforcesUrl("https://codeforces.com/profile/" + cfM.group(1));
            }
        }
    }

    private List<ProfileDto.EducationDto> parseEducation(List<String> lines) {
        List<ProfileDto.EducationDto> list = new ArrayList<>();
        if (lines == null || lines.isEmpty()) return list;

        ProfileDto.EducationDto current = null;
        for (String line : lines) {
            String lower = line.toLowerCase();
            boolean isDegreeLine = lower.contains("b.tech") || lower.contains("btech") ||
                    lower.contains("b.e") || lower.contains("bachelor") ||
                    lower.contains("m.tech") || lower.contains("master") ||
                    lower.contains("mca") || lower.contains("bca") ||
                    lower.contains("ph.d") || lower.contains("degree") ||
                    lower.contains("diploma");

            if (isDegreeLine || current == null) {
                if (current != null) list.add(current);
                current = new ProfileDto.EducationDto();
                current.setDegree(line);
                current.setInstitute("Institute / University");
            } else if (current.getInstitute().equals("Institute / University")) {
                current.setInstitute(line);
            }

            // Extract CGPA / percentage
            Matcher cgpaM = CGPA_PATTERN.matcher(line);
            if (cgpaM.find()) {
                current.setCgpaOrPercent(cgpaM.group());
            } else {
                Matcher pctM = PERCENT_PATTERN.matcher(line);
                if (pctM.find()) {
                    current.setCgpaOrPercent(pctM.group(1) + "%");
                }
            }

            // Extract Year Range
            Matcher yearM = YEAR_RANGE_PATTERN.matcher(line);
            if (yearM.find()) {
                try {
                    int startYear = Integer.parseInt(yearM.group(1));
                    current.setStartDate(LocalDate.of(startYear, 8, 1));
                    String endStr = yearM.group(2);
                    if ("present".equalsIgnoreCase(endStr) || "current".equalsIgnoreCase(endStr)) {
                        current.setCurrent(true);
                    } else {
                        int endYear = Integer.parseInt(endStr);
                        current.setEndDate(LocalDate.of(endYear, 5, 31));
                    }
                } catch (Exception ignored) {}
            }
        }
        if (current != null) list.add(current);
        return list;
    }

    private List<ProfileDto.ExperienceDto> parseExperience(List<String> lines) {
        List<ProfileDto.ExperienceDto> list = new ArrayList<>();
        if (lines == null || lines.isEmpty()) return list;

        ProfileDto.ExperienceDto current = null;
        for (String line : lines) {
            boolean isBullet = line.startsWith("•") || line.startsWith("-") || line.startsWith("*") || line.startsWith("—");

            if (!isBullet && line.length() < 70 && (current == null || current.getBulletPoints() != null && current.getBulletPoints().length > 0)) {
                if (current != null) list.add(current);
                current = new ProfileDto.ExperienceDto();
                current.setRole(line);
                current.setCompany("Company");
                if (line.toLowerCase().contains("intern")) {
                    current.setJobType("internship");
                } else {
                    current.setJobType("full-time");
                }
            } else if (current != null) {
                if (current.getCompany().equals("Company") && !isBullet) {
                    current.setCompany(line);
                } else {
                    String cleanBullet = line.replaceAll("^[•\\-*—\\s]+", "").trim();
                    if (!cleanBullet.isBlank()) {
                        String[] existing = current.getBulletPoints() != null ? current.getBulletPoints() : new String[0];
                        String[] updated = Arrays.copyOf(existing, existing.length + 1);
                        updated[existing.length] = cleanBullet;
                        current.setBulletPoints(updated);

                        // Find tech used in bullet
                        var matched = skillCatalogService.matchInText(cleanBullet);
                        if (!matched.isEmpty()) {
                            Set<String> tech = new LinkedHashSet<>(Arrays.asList(current.getTechUsed() != null ? current.getTechUsed() : new String[0]));
                            matched.forEach(m -> tech.add(m.name()));
                            current.setTechUsed(tech.toArray(new String[0]));
                        }
                    }
                }
            }
        }
        if (current != null) list.add(current);
        return list;
    }

    private List<ProfileDto.ProjectDto> parseProjects(List<String> lines) {
        List<ProfileDto.ProjectDto> list = new ArrayList<>();
        if (lines == null || lines.isEmpty()) return list;

        ProfileDto.ProjectDto current = null;
        for (String line : lines) {
            boolean isBullet = line.startsWith("•") || line.startsWith("-") || line.startsWith("*") || line.startsWith("—");

            if (!isBullet && line.length() < 60 && (current == null || (current.getBulletPoints() != null && current.getBulletPoints().length > 0))) {
                if (current != null) list.add(current);
                current = new ProfileDto.ProjectDto();
                current.setTitle(line);
            } else if (current != null) {
                String cleanBullet = line.replaceAll("^[•\\-*—\\s]+", "").trim();
                if (!cleanBullet.isBlank()) {
                    if (current.getOneLiner() == null && !isBullet) {
                        current.setOneLiner(cleanBullet);
                    } else {
                        String[] existing = current.getBulletPoints() != null ? current.getBulletPoints() : new String[0];
                        String[] updated = Arrays.copyOf(existing, existing.length + 1);
                        updated[existing.length] = cleanBullet;
                        current.setBulletPoints(updated);
                    }

                    // Tech stack extraction
                    var matched = skillCatalogService.matchInText(cleanBullet);
                    if (!matched.isEmpty()) {
                        Set<String> stack = new LinkedHashSet<>(Arrays.asList(current.getTechStack() != null ? current.getTechStack() : new String[0]));
                        matched.forEach(m -> stack.add(m.name()));
                        current.setTechStack(stack.toArray(new String[0]));
                    }
                }
            }
        }
        if (current != null) list.add(current);
        return list;
    }

    private List<ProfileDto.SkillDto> parseSkills(String fullText, List<String> skillSectionLines) {
        // Match skills across entire resume with priority to the skills section
        String skillsText = (skillSectionLines != null && !skillSectionLines.isEmpty()) ?
                String.join(" ", skillSectionLines) : fullText;

        var matched = skillCatalogService.matchInText(skillsText);
        // If skill section had few, also match in full text
        if (matched.size() < 5) {
            var allMatched = skillCatalogService.matchInText(fullText);
            Set<SkillCatalogService.CatalogSkill> union = new LinkedHashSet<>(matched);
            union.addAll(allMatched);
            matched = new ArrayList<>(union);
        }

        List<ProfileDto.SkillDto> list = new ArrayList<>();
        for (var s : matched) {
            ProfileDto.SkillDto dto = new ProfileDto.SkillDto();
            dto.setSkillName(s.name());
            dto.setCategory(s.category());
            list.add(dto);
        }
        return list;
    }

    private List<ProfileDto.AchievementDto> parseAchievements(List<String> lines) {
        List<ProfileDto.AchievementDto> list = new ArrayList<>();
        if (lines == null) return list;
        for (String line : lines) {
            String clean = line.replaceAll("^[•\\-*—\\s]+", "").trim();
            if (!clean.isBlank() && clean.length() > 10) {
                ProfileDto.AchievementDto a = new ProfileDto.AchievementDto();
                a.setTitle(clean.length() > 60 ? clean.substring(0, 60) + "..." : clean);
                a.setDescription(clean);
                list.add(a);
            }
        }
        return list;
    }

    private List<ProfileDto.CertificationDto> parseCertifications(List<String> lines) {
        List<ProfileDto.CertificationDto> list = new ArrayList<>();
        if (lines == null) return list;
        for (String line : lines) {
            String clean = line.replaceAll("^[•\\-*—\\s]+", "").trim();
            if (!clean.isBlank() && clean.length() > 5) {
                ProfileDto.CertificationDto c = new ProfileDto.CertificationDto();
                c.setName(clean);
                list.add(c);
            }
        }
        return list;
    }

    private BigDecimal calculateYoe(List<ProfileDto.ExperienceDto> experiences) {
        if (experiences == null || experiences.isEmpty()) {
            return BigDecimal.ZERO.setScale(1);
        }
        long totalMonths = 0;
        for (var exp : experiences) {
            // Only full-time counts towards YOE (PR-2)
            if ("full-time".equalsIgnoreCase(exp.getJobType()) && exp.getStartDate() != null) {
                LocalDate start = exp.getStartDate();
                LocalDate end = exp.isCurrent() || exp.getEndDate() == null ? LocalDate.now() : exp.getEndDate();
                long months = java.time.temporal.ChronoUnit.MONTHS.between(start, end);
                if (months > 0) {
                    totalMonths += months;
                }
            }
        }
        return BigDecimal.valueOf(totalMonths).divide(BigDecimal.valueOf(12), 1, java.math.RoundingMode.HALF_UP);
    }
}

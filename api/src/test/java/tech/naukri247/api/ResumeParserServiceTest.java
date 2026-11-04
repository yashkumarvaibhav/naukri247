package tech.naukri247.api;

import org.apache.pdfbox.pdmodel.PDDocument;
import org.apache.pdfbox.pdmodel.PDPage;
import org.apache.pdfbox.pdmodel.PDPageContentStream;
import org.apache.pdfbox.pdmodel.encryption.AccessPermission;
import org.apache.pdfbox.pdmodel.encryption.StandardProtectionPolicy;
import org.apache.pdfbox.pdmodel.font.PDType1Font;
import org.apache.pdfbox.pdmodel.font.Standard14Fonts;
import org.apache.poi.xwpf.usermodel.XWPFDocument;
import org.apache.poi.xwpf.usermodel.XWPFParagraph;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.springframework.mock.web.MockMultipartFile;
import tech.naukri247.api.service.ResumeParserService;
import tech.naukri247.api.service.SkillCatalogService;

import java.io.ByteArrayOutputStream;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

class ResumeParserServiceTest {

    private SkillCatalogService skillCatalogService;
    private ResumeParserService resumeParserService;

    @BeforeEach
    void setUp() {
        skillCatalogService = new SkillCatalogService();
        resumeParserService = new ResumeParserService(skillCatalogService);
    }

    @Test
    @DisplayName("PR-4: Over 2 MB file is rejected with exact copy message")
    void testFileOver2Mb() {
        byte[] largeBytes = new byte[2 * 1024 * 1024 + 10]; // > 2MB
        MockMultipartFile file = new MockMultipartFile("file", "resume.pdf", "application/pdf", largeBytes);

        assertThatThrownBy(() -> resumeParserService.parse(file))
                .isInstanceOf(ResumeParserService.ResumeParseException.class)
                .hasMessage("That file is over 2 MB. Try exporting a smaller PDF, or fill your profile by hand.");
    }

    @Test
    @DisplayName("PR-4: Unsupported file type is rejected with exact copy message")
    void testUnsupportedFileType() {
        MockMultipartFile file = new MockMultipartFile("file", "resume.png", "image/png", new byte[]{1, 2, 3});

        assertThatThrownBy(() -> resumeParserService.parse(file))
                .isInstanceOf(ResumeParserService.ResumeParseException.class)
                .hasMessage("We can read PDF or Word (.docx) files. Please upload one of those, or fill your profile by hand.");
    }

    @Test
    @DisplayName("PR-4: Password-protected PDF is rejected with exact copy message")
    void testPasswordProtectedPdf() throws Exception {
        ByteArrayOutputStream out = new ByteArrayOutputStream();
        try (PDDocument doc = new PDDocument()) {
            PDPage page = new PDPage();
            doc.addPage(page);

            AccessPermission ap = new AccessPermission();
            StandardProtectionPolicy spp = new StandardProtectionPolicy("secret123", "", ap);
            doc.protect(spp);
            doc.save(out);
        }

        MockMultipartFile file = new MockMultipartFile("file", "locked.pdf", "application/pdf", out.toByteArray());

        assertThatThrownBy(() -> resumeParserService.parse(file))
                .isInstanceOf(ResumeParserService.ResumeParseException.class)
                .hasMessage("This PDF is password-protected, so we can't read it. Upload an unlocked copy or fill your profile by hand.");
    }

    @Test
    @DisplayName("PR-4: Scanned or image-only PDF with no text is rejected with exact copy message")
    void testEmptyScannedPdf() throws Exception {
        ByteArrayOutputStream out = new ByteArrayOutputStream();
        try (PDDocument doc = new PDDocument()) {
            PDPage page = new PDPage();
            doc.addPage(page);
            doc.save(out);
        }

        MockMultipartFile file = new MockMultipartFile("file", "scanned.pdf", "application/pdf", out.toByteArray());

        assertThatThrownBy(() -> resumeParserService.parse(file))
                .isInstanceOf(ResumeParserService.ResumeParseException.class)
                .hasMessage("This looks like a scanned image — there's no text we can read. Upload a PDF exported from Word/Docs/LaTeX, or fill your profile by hand.");
    }

    @Test
    @DisplayName("PR-3: Valid PDF parses into draft profile and matches skills without saving")
    void testValidPdfParsing() throws Exception {
        ByteArrayOutputStream out = new ByteArrayOutputStream();
        try (PDDocument doc = new PDDocument()) {
            PDPage page = new PDPage();
            doc.addPage(page);
            try (PDPageContentStream stream = new PDPageContentStream(doc, page)) {
                stream.beginText();
                stream.setFont(new PDType1Font(Standard14Fonts.FontName.HELVETICA), 12);
                stream.setLeading(14.5f);
                stream.showText("Yash Vaibhav");
                stream.newLine();
                stream.showText("Software Engineer | yash@example.com | 9876543210");
                stream.newLine();
                stream.showText("Education");
                stream.newLine();
                stream.showText("B.Tech in Computer Science, IIIT Delhi, 2020 - 2024, CGPA: 8.9 / 10");
                stream.newLine();
                stream.showText("Experience");
                stream.newLine();
                stream.showText("Software Engineer Intern, Acme Labs, 2023 - 2024");
                stream.newLine();
                stream.showText("- Built backend microservices in Go, Python, and PostgreSQL");
                stream.newLine();
                stream.showText("Skills");
                stream.newLine();
                stream.showText("Languages: Python, Go, TypeScript, Java, SQL, Rust");
                stream.newLine();
                stream.showText("Frameworks: React, Spring Boot, FastAPI, Docker, Kubernetes");
                stream.endText();
            }
            doc.save(out);
        }

        MockMultipartFile file = new MockMultipartFile("file", "resume.pdf", "application/pdf", out.toByteArray());

        var draft = resumeParserService.parse(file);

        assertThat(draft).isNotNull();
        assertThat(draft.draftProfile().getFullName()).isEqualTo("Yash Vaibhav");
        assertThat(draft.draftProfile().getContactEmail()).isEqualTo("yash@example.com");
        assertThat(draft.draftProfile().getPhone()).isEqualTo("9876543210");

        // Skills recognized
        assertThat(draft.recognizedSkillsCount()).isGreaterThanOrEqualTo(5);
        assertThat(draft.draftProfile().getSkills())
                .extracting("skillName")
                .contains("Python", "Go", "PostgreSQL", "React", "Docker");

        // Section statuses (U-8)
        assertThat(draft.sectionStatuses().get("Basics")).isEqualTo("Found");
        assertThat(draft.sectionStatuses().get("Education")).isEqualTo("Found");
        assertThat(draft.sectionStatuses().get("Experience")).isEqualTo("Check this"); // internship detected
        assertThat(draft.sectionStatuses().get("Work preferences")).isEqualTo("Empty");

        assertThat(draft.message()).contains("We filled");
    }

    @Test
    @DisplayName("PR-3: Valid DOCX parses into draft profile")
    void testValidDocxParsing() throws Exception {
        ByteArrayOutputStream out = new ByteArrayOutputStream();
        try (XWPFDocument doc = new XWPFDocument()) {
            XWPFParagraph p1 = doc.createParagraph();
            p1.createRun().setText("Priya Sharma");
            XWPFParagraph p2 = doc.createParagraph();
            p2.createRun().setText("priya@example.com | 9988776655 | github.com/priyasharma");
            XWPFParagraph p3 = doc.createParagraph();
            p3.createRun().setText("Skills: Java, Spring Boot, AWS, Docker, Kubernetes, MySQL");
            doc.write(out);
        }

        MockMultipartFile file = new MockMultipartFile(
                "file",
                "resume.docx",
                "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
                out.toByteArray()
        );

        var draft = resumeParserService.parse(file);

        assertThat(draft).isNotNull();
        assertThat(draft.draftProfile().getFullName()).isEqualTo("Priya Sharma");
        assertThat(draft.draftProfile().getContactEmail()).isEqualTo("priya@example.com");
        assertThat(draft.draftProfile().getGithubUrl()).isEqualTo("https://github.com/priyasharma");
        assertThat(draft.draftProfile().getSkills()).extracting("skillName").contains("Java", "Spring Boot", "AWS");
    }
}

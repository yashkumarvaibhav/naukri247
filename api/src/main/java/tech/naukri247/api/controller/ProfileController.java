package tech.naukri247.api.controller;

import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.web.bind.annotation.*;
import org.springframework.web.multipart.MultipartFile;
import tech.naukri247.api.dto.ProfileDto;
import tech.naukri247.api.security.UserPrincipal;
import tech.naukri247.api.service.ProfileService;
import tech.naukri247.api.service.ResumeParserService;
import tech.naukri247.api.service.SkillCatalogService;
import tech.naukri247.api.service.TaxonomyService;

import java.util.Map;

@RestController
@RequestMapping("/api/profile")
public class ProfileController {

    private final ProfileService profileService;
    private final ResumeParserService resumeParserService;
    private final SkillCatalogService skillCatalogService;
    private final TaxonomyService taxonomyService;

    public ProfileController(
            ProfileService profileService,
            ResumeParserService resumeParserService,
            SkillCatalogService skillCatalogService,
            TaxonomyService taxonomyService) {
        this.profileService = profileService;
        this.resumeParserService = resumeParserService;
        this.skillCatalogService = skillCatalogService;
        this.taxonomyService = taxonomyService;
    }

    @GetMapping
    public ResponseEntity<?> getProfile(@AuthenticationPrincipal UserPrincipal principal) {
        var profileOpt = profileService.getProfile(principal.user().getId());
        if (profileOpt.isEmpty()) {
            // Return empty draft with user's email if profile not yet created
            ProfileDto empty = new ProfileDto();
            empty.setUserId(principal.user().getId());
            empty.setContactEmail(principal.user().getEmail());
            return ResponseEntity.ok(empty);
        }
        return ResponseEntity.ok(profileOpt.get());
    }

    @PutMapping
    public ResponseEntity<?> saveProfile(@RequestBody ProfileDto input, @AuthenticationPrincipal UserPrincipal principal) {
        try {
            ProfileDto saved = profileService.saveProfile(principal.user().getId(), input);
            return ResponseEntity.ok(saved);
        } catch (IllegalArgumentException e) {
            return ResponseEntity.status(HttpStatus.BAD_REQUEST).body(Map.of("message", e.getMessage()));
        }
    }

    @PostMapping("/resume/parse")
    public ResponseEntity<?> parseResume(
            @RequestParam("file") MultipartFile file,
            @AuthenticationPrincipal UserPrincipal principal) {
        try {
            var draft = resumeParserService.parse(file);
            return ResponseEntity.ok(draft);
        } catch (ResumeParserService.ResumeParseException e) {
            return ResponseEntity.status(HttpStatus.BAD_REQUEST).body(Map.of("message", e.getMessage()));
        }
    }

    @GetMapping("/taxonomy")
    public ResponseEntity<?> getTaxonomy() {
        return ResponseEntity.ok(taxonomyService.getDomains());
    }

    @GetMapping("/skills/search")
    public ResponseEntity<?> searchSkills(
            @RequestParam(value = "q", required = false) String query,
            @RequestParam(value = "limit", defaultValue = "20") int limit) {
        return ResponseEntity.ok(skillCatalogService.search(query, Math.min(100, Math.max(1, limit))));
    }
}

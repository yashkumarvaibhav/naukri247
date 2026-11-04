package tech.naukri247.api.entity;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import jakarta.persistence.Table;

import java.time.Instant;

@Entity
@Table(name = "resume_uploads", schema = "app")
public class ResumeUpload {

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    private Long id;

    @Column(name = "user_id", nullable = false)
    private Long userId;

    @Column(nullable = false)
    private String filename;

    @Column(name = "file_size", nullable = false)
    private int fileSize;

    @Column(name = "content_type", nullable = false)
    private String contentType;

    @Column(name = "parse_status", nullable = false)
    private String parseStatus;

    @Column(name = "created_at", nullable = false, updatable = false)
    private Instant createdAt;

    public ResumeUpload() {
        this.createdAt = Instant.now();
    }

    public ResumeUpload(Long userId, String filename, int fileSize, String contentType, String parseStatus) {
        this();
        this.userId = userId;
        this.filename = filename;
        this.fileSize = fileSize;
        this.contentType = contentType;
        this.parseStatus = parseStatus;
    }

    public Long getId() {
        return id;
    }

    public void setId(Long id) {
        this.id = id;
    }

    public Long getUserId() {
        return userId;
    }

    public void setUserId(Long userId) {
        this.userId = userId;
    }

    public String getFilename() {
        return filename;
    }

    public void setFilename(String filename) {
        this.filename = filename;
    }

    public int getFileSize() {
        return fileSize;
    }

    public void setFileSize(int fileSize) {
        this.fileSize = fileSize;
    }

    public String getContentType() {
        return contentType;
    }

    public void setContentType(String contentType) {
        this.contentType = contentType;
    }

    public String getParseStatus() {
        return parseStatus;
    }

    public void setParseStatus(String parseStatus) {
        this.parseStatus = parseStatus;
    }

    public Instant getCreatedAt() {
        return createdAt;
    }
}

# Backend — File / Media Upload Module Design (Updated)

## 1. Purpose

This module handles file uploads for:

- Profile images
- Patient medical reports
- Prescriptions
- Therapist verification/KYC documents
- Session-related documents

Architecture:

```txt
Hostinger VPS → Go Backend + PostgreSQL
AWS S3 → File Storage
```

Backend stores **metadata in PostgreSQL**.
Actual files are stored in **AWS S3**.

---

# 2. Upload Architecture Decision

## Phase 1 (Recommended): Backend Proxy Upload

```txt
Client → Backend → AWS S3
```

### Why?

- Easier for interns to implement
- Backend validates file type/size/content
- Backend validates permissions
- Easier audit logging
- Easier debugging
- No direct frontend S3 complexity

---

## Future Optimization: Signed Upload URL

```txt
Client → Backend → Get signed upload URL
Client → S3 direct upload
Client → Backend confirms upload
```

Use later when:

- uploads become large
- traffic increases
- backend bandwidth costs rise

For MVP → use backend proxy upload.

---

# 3. S3 Bucket Strategy

## Buckets

```txt
physio-prod-files
physio-staging-files
```

All buckets remain **private**.

---

## S3 Folder Structure

```txt
prod/profile-images/users/{user_id}/{file_id}.jpg
prod/medical-files/patients/{patient_id}/{file_id}.pdf
prod/therapist-verification/therapists/{therapist_id}/{file_id}.pdf
prod/session-files/bookings/{booking_id}/{file_id}.pdf
```

Do NOT use raw original filenames as storage keys.

---

# 4. File Categories

```txt
PROFILE_IMAGE
PATIENT_MEDICAL_REPORT
PRESCRIPTION
THERAPIST_VERIFICATION_DOCUMENT
SESSION_DOCUMENT
```

---

# 5. Database Schema

## file_uploads table

```sql
CREATE TABLE file_uploads (
    id UUID PRIMARY KEY,

    owner_user_id UUID NOT NULL REFERENCES users(id),

    entity_type VARCHAR(64) NOT NULL,
    entity_id UUID NULL,

    file_category VARCHAR(64) NOT NULL,

    original_file_name VARCHAR(255) NOT NULL,
    stored_file_name VARCHAR(255) NOT NULL,

    storage_provider VARCHAR(32) NOT NULL DEFAULT 'S3',
    bucket_name VARCHAR(255) NOT NULL,
    storage_key TEXT NOT NULL UNIQUE,

    mime_type VARCHAR(128) NOT NULL,
    file_extension VARCHAR(16) NOT NULL,
    size_bytes BIGINT NOT NULL CHECK (size_bytes > 0),

    checksum_sha256 VARCHAR(128) NULL,

    visibility VARCHAR(32) NOT NULL DEFAULT 'PRIVATE',
    content_disposition VARCHAR(32) DEFAULT 'inline',

    status VARCHAR(32) NOT NULL DEFAULT 'ACTIVE',

    uploaded_by UUID NOT NULL REFERENCES users(id),
    deleted_by UUID NULL REFERENCES users(id),

    replaced_by_file_id UUID NULL REFERENCES file_uploads(id),

    download_count BIGINT NOT NULL DEFAULT 0,
    last_accessed_at TIMESTAMP NULL,

    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP NULL
);
```

---

## file_access_logs table

```sql
CREATE TABLE file_access_logs (
    id UUID PRIMARY KEY,
    file_id UUID NOT NULL REFERENCES file_uploads(id),
    accessed_by UUID NOT NULL REFERENCES users(id),
    action VARCHAR(32) NOT NULL,
    ip_address VARCHAR(64),
    user_agent TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT now()
);
```

---

## entity_type values

```txt
USER
PATIENT
THERAPIST
BOOKING
TREATMENT_PLAN
SESSION
```

---

## status values

```txt
ACTIVE
REPLACED
DELETED
FAILED
```

---

# 6. Indexes

```sql
CREATE INDEX idx_file_uploads_owner_user_id ON file_uploads(owner_user_id);
CREATE INDEX idx_file_uploads_entity ON file_uploads(entity_type, entity_id);
CREATE INDEX idx_file_uploads_category ON file_uploads(file_category);
CREATE INDEX idx_file_uploads_status ON file_uploads(status);
CREATE INDEX idx_file_access_logs_file_id ON file_access_logs(file_id);
```

---

# 7. API Design

## Upload File

```http
POST /api/v1/files/upload
```

Request:

```txt
multipart/form-data
```

Fields:

- file
- file_category
- entity_type
- entity_id

Backend validations:

- file size
- MIME type
- file extension
- file signature/magic bytes validation
- role ownership validation

---

## Get File Metadata

```http
GET /api/v1/files/{file_id}
```

Returns metadata only.

---

## Generate Download URL

```http
GET /api/v1/files/{file_id}/download-url
```

Returns:

- signed URL
- expiry time (5 minutes)

Updates:

- download_count
- last_accessed_at
- file_access_logs

---

## Replace File

```http
POST /api/v1/files/{file_id}/replace
```

Behavior:

- old file → REPLACED
- new file uploaded
- new DB row created
- old row stores `replaced_by_file_id`

---

## Soft Delete File

```http
DELETE /api/v1/files/{file_id}
```

Behavior:

- mark DELETED
- set deleted_at
- set deleted_by

---

# 8. Allowed File Types

## Profile Images

- image/jpeg
- image/png
- image/webp

Max Size: 2 MB

---

## Medical Documents

- application/pdf
- image/jpeg
- image/png
- image/webp

Max Size: 10 MB

---

## Verification Documents

- application/pdf
- image/jpeg
- image/png

Max Size: 5 MB

---

# 9. Ownership Rules

## Patient

Can upload:

- profile image
- medical reports
- prescriptions

Can access only their own files.

---

## Therapist

Can upload:

- profile image
- verification documents
- booking/session related documents

Only if assigned to the respective booking/treatment plan.

Cannot directly access unrelated patient medical records.

---

## Admin

Can access all files.

Can verify therapist documents.

---

# 10. Access Control Rules

Before download:

- validate user identity
- validate role permissions
- validate ownership
- validate entity association

Then generate signed URL.

---

# 11. Security Rules

- Keep S3 buckets private
- Use signed download URLs
- Validate MIME type
- Validate file extension
- Validate file signature
- Malware scanning (future)
- Audit sensitive downloads

---

# 12. Rate Limiting

Profile image uploads → 10/hour

Medical file uploads → 30/hour

Download URL generation → 60/hour

---

# 13. Soft Delete Cleanup Job

Daily cron job:

Deletes S3 files where:

- status = DELETED
- deleted_at > 30 days

Can optionally archive to cheaper storage later.

---

# 14. Profile Integration

User profile table should store:

```sql
profile_image_file_id UUID NULL REFERENCES file_uploads(id)
```

This allows fast retrieval of current profile image.

---

# 15. Future Improvements

Phase 2:

- direct signed uploads
- antivirus scanning
- image compression
- CDN delivery
- lifecycle archival

---

# Final Recommendation

For current MVP:

```txt
Hostinger VPS → backend + database
AWS S3 → secure private file storage
```

This design is now **production safer**, intern-friendly, and scalable enough for future growth.


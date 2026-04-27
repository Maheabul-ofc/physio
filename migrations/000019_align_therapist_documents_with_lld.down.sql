-- 000019_align_therapist_documents_with_lld.down.sql
-- (Rollback logic is complex, usually just dropping the new columns)
ALTER TABLE therapist_documents ADD COLUMN therapist_id UUID REFERENCES users(id);
UPDATE therapist_documents d SET therapist_id = p.user_id FROM therapist_profiles p WHERE d.therapist_profile_id = p.id;
ALTER TABLE therapist_documents DROP COLUMN therapist_profile_id;
-- ...rest of rollback...

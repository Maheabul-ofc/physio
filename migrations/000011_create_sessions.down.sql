DROP INDEX IF EXISTS idx_sessions_scheduled_status;
DROP INDEX IF EXISTS idx_sessions_treatment_plan_id;
DROP INDEX IF EXISTS idx_sessions_patient_id;
DROP INDEX IF EXISTS idx_sessions_therapist_id;
DROP TABLE IF EXISTS sessions;
DROP TYPE  IF EXISTS session_status;

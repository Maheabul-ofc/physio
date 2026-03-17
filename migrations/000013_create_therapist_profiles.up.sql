CREATE TYPE therapist_status    AS ENUM ('ACTIVE', 'INACTIVE', 'SUSPENDED');
CREATE TYPE commission_profile  AS ENUM ('REGULAR', 'GOLD');

CREATE TABLE IF NOT EXISTS therapist_profiles (
    user_id             UUID                PRIMARY KEY REFERENCES users(id),

    -- Identity (name and profile_pic_url are in the users table)
    gender              VARCHAR(10),                        -- MALE / FEMALE / OTHER

    -- Location (used by matching algorithm for proximity)
    address_text        TEXT,
    latitude            NUMERIC(9, 6),
    longitude           NUMERIC(9, 6),

    -- Professional
    qualification       TEXT,                              -- e.g. "BPT, MPT (Ortho)"
    specialization      TEXT,                              -- e.g. "Orthopedic" / "Sports" / "Neurological"
    bio                 TEXT,
    experience_years    INT,
    is_verified         BOOLEAN             NOT NULL DEFAULT FALSE,

    -- Performance (maintained by session completion jobs)
    rating              NUMERIC(3, 2),                     -- avg rating, updated after each session rating
    unfulfilled_count   INT                 NOT NULL DEFAULT 0,

    -- Business
    status              therapist_status    NOT NULL DEFAULT 'ACTIVE',
    commission_profile  commission_profile  NOT NULL DEFAULT 'REGULAR',

    created_at          TIMESTAMPTZ         NOT NULL DEFAULT NOW()
);

-- matching: query only active, verified therapists
CREATE INDEX IF NOT EXISTS idx_therapist_profiles_active_verified
    ON therapist_profiles(status, is_verified)
    WHERE status = 'ACTIVE' AND is_verified = TRUE;

-- proximity matching: lat/lng range queries
CREATE INDEX IF NOT EXISTS idx_therapist_profiles_location
    ON therapist_profiles(latitude, longitude);

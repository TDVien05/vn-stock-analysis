-- Sign in with Google: the Google account id, and proof that the user controls the email.
ALTER TABLE users ADD COLUMN google_sub TEXT UNIQUE;
ALTER TABLE users ADD COLUMN email_verified_at TIMESTAMPTZ;
-- The seeded owner is created from the operator's own config, so its email counts as verified.
UPDATE users SET email_verified_at = now() WHERE role = 'admin';

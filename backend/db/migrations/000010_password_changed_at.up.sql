-- Sessions issued before this moment are refused, so a password change signs out every other device.
ALTER TABLE users ADD COLUMN password_changed_at TIMESTAMPTZ;

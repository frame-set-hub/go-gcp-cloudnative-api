-- UNIQUE(email) already creates a unique index; idx_users_email was redundant.
DROP INDEX IF EXISTS idx_users_email;

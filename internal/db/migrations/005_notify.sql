-- Schema v5: email notifications (sent through SES, see internal/mail).
-- Alerts start on; the recipient falls back to contact_email.

INSERT OR IGNORE INTO settings (key, value) VALUES
  ('notify_email', ''),
  ('notify_guestbook', '1'),
  ('notify_admin', '1');

-- Members of the role reach the club only with a passkey or an authenticator app; the server always asks admins for one.
ALTER TABLE roles ADD COLUMN second_factor boolean NOT NULL DEFAULT false;

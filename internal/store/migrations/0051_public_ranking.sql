-- The public ranking behind the QR code of a result sheet. Both tables have no archive trigger on purpose: sheets are
-- reprinted and the club adds the address of its own ranking after the event is closed. The code is kept readable
-- because it is printed again.
CREATE TABLE ranking_codes (
    code            text PRIMARY KEY,
    tenant_id       bigint NOT NULL,
    registration_id bigint NOT NULL UNIQUE,
    FOREIGN KEY (registration_id, tenant_id) REFERENCES registrations(id, tenant_id) ON DELETE CASCADE
);

CREATE TABLE ranking_pages (
    event_id  bigint PRIMARY KEY,
    tenant_id bigint NOT NULL,
    url       text NOT NULL,
    FOREIGN KEY (event_id, tenant_id) REFERENCES events(id, tenant_id) ON DELETE CASCADE
);

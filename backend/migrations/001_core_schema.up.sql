CREATE TABLE departments (
    id         BIGSERIAL PRIMARY KEY,
    name       VARCHAR(100) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    employee_id   VARCHAR(30)  NOT NULL UNIQUE,
    name          VARCHAR(120) NOT NULL,
    email         VARCHAR(255) NOT NULL,
    password_hash TEXT         NOT NULL,
    department_id BIGINT REFERENCES departments(id) ON DELETE SET NULL,
    role          VARCHAR(20)  NOT NULL DEFAULT 'EMPLOYEE'
                  CHECK (role IN ('EMPLOYEE','SUPPORT','ADMIN')),
    is_active     BOOLEAN      NOT NULL DEFAULT TRUE,
    phone         VARCHAR(20),
    designation   VARCHAR(100),
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_lower_uq ON users (lower(email));
CREATE INDEX users_department_idx ON users (department_id);
CREATE INDEX users_role_idx ON users (role) WHERE is_active;

CREATE SEQUENCE ticket_number_seq START 1;

CREATE TABLE tickets (
    id            BIGSERIAL PRIMARY KEY,
    ticket_number VARCHAR(20) NOT NULL UNIQUE
                  DEFAULT ('TKT-' || lpad(nextval('ticket_number_seq')::text, 6, '0')),
    created_by    BIGINT       NOT NULL REFERENCES users(id),
    category      VARCHAR(20)  NOT NULL CHECK (category IN ('IT','HR','FACILITY','OTHER')),
    subject       VARCHAR(200) NOT NULL,
    description   TEXT         NOT NULL,
    priority      VARCHAR(20)  NOT NULL DEFAULT 'MEDIUM'
                  CHECK (priority IN ('LOW','MEDIUM','HIGH','CRITICAL')),
    status        VARCHAR(20)  NOT NULL DEFAULT 'OPEN'
                  CHECK (status IN ('OPEN','ASSIGNED','IN_PROGRESS','RESOLVED','CLOSED','CANCELLED')),
    assigned_to   BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    resolved_at   TIMESTAMPTZ
);
CREATE INDEX tickets_created_by_idx ON tickets (created_by, created_at DESC);
CREATE INDEX tickets_assigned_to_idx ON tickets (assigned_to) WHERE assigned_to IS NOT NULL;
CREATE INDEX tickets_status_idx ON tickets (status);
CREATE INDEX tickets_priority_idx ON tickets (priority);
CREATE INDEX tickets_category_idx ON tickets (category);
CREATE INDEX tickets_created_at_idx ON tickets (created_at DESC);

CREATE TABLE comments (
    id          BIGSERIAL PRIMARY KEY,
    ticket_id   BIGINT      NOT NULL REFERENCES tickets(id) ON DELETE CASCADE,
    user_id     BIGINT      NOT NULL REFERENCES users(id),
    comment     TEXT        NOT NULL,
    is_internal BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX comments_ticket_idx ON comments (ticket_id, created_at);

-- One row per change: status change, assignment, priority change, edit, creation.
CREATE TABLE ticket_history (
    id         BIGSERIAL PRIMARY KEY,
    ticket_id  BIGINT      NOT NULL REFERENCES tickets(id) ON DELETE CASCADE,
    changed_by BIGINT      NOT NULL REFERENCES users(id),
    action     VARCHAR(20) NOT NULL
               CHECK (action IN ('CREATED','STATUS_CHANGE','ASSIGNED','PRIORITY_CHANGE','UPDATED','CANCELLED')),
    old_status VARCHAR(20),
    new_status VARCHAR(20),
    old_value  VARCHAR(200),
    new_value  VARCHAR(200),
    note       TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX ticket_history_ticket_idx ON ticket_history (ticket_id, created_at);

CREATE TABLE feedback (
    id         BIGSERIAL PRIMARY KEY,
    created_by BIGINT       NOT NULL REFERENCES users(id),
    type       VARCHAR(20)  NOT NULL CHECK (type IN ('FEEDBACK','SUGGESTION','COMPLAINT','APPRECIATION')),
    subject    VARCHAR(200) NOT NULL,
    message    TEXT         NOT NULL,
    status     VARCHAR(20)  NOT NULL DEFAULT 'NEW' CHECK (status IN ('NEW','REVIEWED','ACTIONED','ARCHIVED')),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE INDEX feedback_created_by_idx ON feedback (created_by, created_at DESC);
CREATE INDEX feedback_status_idx ON feedback (status);
CREATE INDEX feedback_type_idx ON feedback (type);

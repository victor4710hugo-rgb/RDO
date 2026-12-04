-- ============================================================================
-- Migration 0004: Núcleo de Pessoas (PES-XXXX), Vínculo 1:1 e Alocações
-- ============================================================================
-- Regras aplicadas:
-- 1. Recria `workers` preservando registros existentes e gerando `order_number`
--    sequencial (`PES-0001`...), sem criar trabalhadores automáticos para `users`.
-- 2. Reconstrói `work_order_assignments` e `activity_assignments` migrando 100%
--    das alocações existentes: traduz `user_id` -> `worker_id` apenas quando o
--    vínculo já existir em `workers`; caso contrário, preserva `user_id` legado
--    sem descartar o registro nem inventar trabalhador fictício.
-- ============================================================================

PRAGMA defer_foreign_keys = ON;

-- ----------------------------------------------------------------------------
-- 1. Recriação segura de `workers` com `order_number` e `client_id`
-- ----------------------------------------------------------------------------
CREATE TABLE workers_new (
    id TEXT PRIMARY KEY,
    order_number TEXT NOT NULL UNIQUE,
    organization_id TEXT,
    client_id TEXT,
    user_id TEXT UNIQUE,
    name TEXT NOT NULL,
    document TEXT,
    job_title TEXT,
    worker_type TEXT NOT NULL CHECK (worker_type IN ('internal','contractor','client')),
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','inactive')),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT,
    FOREIGN KEY (organization_id) REFERENCES organizations(id),
    FOREIGN KEY (client_id) REFERENCES clients(id),
    FOREIGN KEY (user_id) REFERENCES users(id)
);

-- Copia apenas pessoas já cadastradas em `workers`, gerando PES-0001, PES-0002...
INSERT INTO workers_new (
    id, order_number, organization_id, client_id, user_id,
    name, document, job_title, worker_type, status, created_at, updated_at, deleted_at
)
SELECT
    id,
    printf('PES-%04d', ROW_NUMBER() OVER (ORDER BY created_at, id)),
    organization_id,
    NULL,
    user_id,
    name,
    document,
    job_title,
    worker_type,
    status,
    created_at,
    updated_at,
    NULL
FROM workers;

DROP TABLE workers;
ALTER TABLE workers_new RENAME TO workers;

CREATE INDEX idx_workers_organization ON workers(organization_id);
CREATE INDEX idx_workers_client ON workers(client_id);
CREATE INDEX idx_workers_status ON workers(status);

-- ----------------------------------------------------------------------------
-- 2. Migração preservando dados de `work_order_assignments`
-- ----------------------------------------------------------------------------
CREATE TABLE work_order_assignments_new (
    id TEXT PRIMARY KEY,
    work_order_id TEXT NOT NULL,
    worker_id TEXT,
    team_id TEXT,
    user_id TEXT,
    assignment_role TEXT NOT NULL DEFAULT 'executor'
        CHECK (assignment_role IN ('executor','leader','co_leader','inspector')),
    start_date TEXT,
    end_date TEXT,
    created_at TEXT NOT NULL,
    CHECK (
        (worker_id IS NOT NULL AND team_id IS NULL AND user_id IS NULL) OR
        (worker_id IS NULL AND team_id IS NOT NULL AND user_id IS NULL) OR
        (worker_id IS NULL AND team_id IS NULL AND user_id IS NOT NULL)
    ),
    CHECK (end_date IS NULL OR start_date IS NULL OR end_date >= start_date),
    FOREIGN KEY (work_order_id) REFERENCES work_orders(id),
    FOREIGN KEY (worker_id) REFERENCES workers(id),
    FOREIGN KEY (team_id) REFERENCES teams(id),
    FOREIGN KEY (user_id) REFERENCES users(id)
);

INSERT INTO work_order_assignments_new (
    id, work_order_id, worker_id, team_id, user_id, assignment_role, start_date, end_date, created_at
)
SELECT
    oa.id,
    oa.work_order_id,
    CASE
        WHEN oa.team_id IS NOT NULL THEN NULL
        ELSE (SELECT w.id FROM workers w WHERE w.user_id = oa.user_id LIMIT 1)
    END AS worker_id,
    oa.team_id,
    CASE
        WHEN oa.team_id IS NOT NULL THEN NULL
        WHEN EXISTS (SELECT 1 FROM workers w WHERE w.user_id = oa.user_id) THEN NULL
        ELSE oa.user_id
    END AS user_id,
    CASE LOWER(TRIM(COALESCE(oa.assignment_role, '')))
        WHEN 'leader' THEN 'leader'
        WHEN 'lider' THEN 'leader'
        WHEN 'co_leader' THEN 'co_leader'
        WHEN 'colider' THEN 'co_leader'
        WHEN 'inspector' THEN 'inspector'
        WHEN 'fiscal' THEN 'inspector'
        ELSE 'executor'
    END AS assignment_role,
    oa.start_date,
    oa.end_date,
    oa.created_at
FROM work_order_assignments oa;

DROP TABLE work_order_assignments;
ALTER TABLE work_order_assignments_new RENAME TO work_order_assignments;

CREATE INDEX idx_wo_assignments_wo ON work_order_assignments(work_order_id);
CREATE INDEX idx_wo_assignments_worker ON work_order_assignments(worker_id);
CREATE INDEX idx_wo_assignments_team ON work_order_assignments(team_id);

-- ----------------------------------------------------------------------------
-- 3. Migração preservando dados de `activity_assignments`
-- ----------------------------------------------------------------------------
CREATE TABLE activity_assignments_new (
    id TEXT PRIMARY KEY,
    activity_id TEXT NOT NULL,
    worker_id TEXT,
    team_id TEXT,
    user_id TEXT,
    assignment_role TEXT NOT NULL DEFAULT 'executor'
        CHECK (assignment_role IN ('executor','leader','co_leader','inspector')),
    start_date TEXT,
    end_date TEXT,
    created_at TEXT NOT NULL,
    CHECK (
        (worker_id IS NOT NULL AND team_id IS NULL AND user_id IS NULL) OR
        (worker_id IS NULL AND team_id IS NOT NULL AND user_id IS NULL) OR
        (worker_id IS NULL AND team_id IS NULL AND user_id IS NOT NULL)
    ),
    CHECK (end_date IS NULL OR start_date IS NULL OR end_date >= start_date),
    FOREIGN KEY (activity_id) REFERENCES activities(id),
    FOREIGN KEY (worker_id) REFERENCES workers(id),
    FOREIGN KEY (team_id) REFERENCES teams(id),
    FOREIGN KEY (user_id) REFERENCES users(id)
);

INSERT INTO activity_assignments_new (
    id, activity_id, worker_id, team_id, user_id, assignment_role, start_date, end_date, created_at
)
SELECT
    aa.id,
    aa.activity_id,
    CASE
        WHEN aa.team_id IS NOT NULL THEN NULL
        ELSE (SELECT w.id FROM workers w WHERE w.user_id = aa.user_id LIMIT 1)
    END AS worker_id,
    aa.team_id,
    CASE
        WHEN aa.team_id IS NOT NULL THEN NULL
        WHEN EXISTS (SELECT 1 FROM workers w WHERE w.user_id = aa.user_id) THEN NULL
        ELSE aa.user_id
    END AS user_id,
    CASE LOWER(TRIM(COALESCE(aa.assignment_role, '')))
        WHEN 'leader' THEN 'leader'
        WHEN 'lider' THEN 'leader'
        WHEN 'co_leader' THEN 'co_leader'
        WHEN 'colider' THEN 'co_leader'
        WHEN 'inspector' THEN 'inspector'
        WHEN 'fiscal' THEN 'inspector'
        ELSE 'executor'
    END AS assignment_role,
    aa.start_date,
    aa.end_date,
    aa.created_at
FROM activity_assignments aa;

DROP TABLE activity_assignments;
ALTER TABLE activity_assignments_new RENAME TO activity_assignments;

CREATE INDEX idx_act_assignments_activity ON activity_assignments(activity_id);
CREATE INDEX idx_act_assignments_worker ON activity_assignments(worker_id);
CREATE INDEX idx_act_assignments_team ON activity_assignments(team_id);

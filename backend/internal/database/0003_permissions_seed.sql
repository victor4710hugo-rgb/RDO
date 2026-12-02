INSERT OR IGNORE INTO permissions (id, code, description) VALUES
  ('perm-projects-read', 'projects.read', 'Visualizar projetos'),
  ('perm-projects-write', 'projects.write', 'Criar e editar projetos'),
  ('perm-os-read', 'work_orders.read', 'Visualizar ordens de serviço'),
  ('perm-os-write', 'work_orders.write', 'Criar e editar ordens de serviço'),
  ('perm-activities-read', 'activities.read', 'Visualizar atividades'),
  ('perm-activities-write', 'activities.write', 'Criar e editar atividades'),
  ('perm-rdo-read', 'rdo.read', 'Visualizar relatórios diários (RDO)'),
  ('perm-rdo-write', 'rdo.write', 'Criar, editar e enviar RDOs'),
  ('perm-rdo-approve', 'rdo.approve', 'Aprovar, rejeitar e fechar RDOs'),
  ('perm-sync-pull', 'sync.pull', 'Baixar dados para sincronização offline'),
  ('perm-sync-push', 'sync.push', 'Enviar dados sincronizados'),
  ('perm-users-manage', 'users.manage', 'Gerenciar usuários do sistema'),
  ('perm-roles-manage', 'roles.manage', 'Gerenciar papéis e permissões');

INSERT OR IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE LOWER(r.name) = 'admin';

INSERT OR IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN permissions p ON p.code IN (
  'projects.read',
  'work_orders.read',
  'activities.read',
  'rdo.read',
  'rdo.write',
  'rdo.approve',
  'sync.pull',
  'sync.push'
)
WHERE LOWER(r.name) = 'gerente';

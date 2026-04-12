CREATE UNIQUE INDEX IF NOT EXISTS uq_idx_repositories_full_name 
ON repositories(owner, name);
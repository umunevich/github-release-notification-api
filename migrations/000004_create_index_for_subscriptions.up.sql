CREATE INDEX IF NOT EXISTS idx_subscriptions_repo_confirmed
ON subscriptions(repository_id, confirmed);
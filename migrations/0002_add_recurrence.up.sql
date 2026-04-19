ALTER TABLE tasks ADD COLUMN scheduled_date DATE DEFAULT NULL;
ALTER TABLE tasks ADD COLUMN recurrence_type VARCHAR(20) DEFAULT NULL;
ALTER TABLE tasks ADD COLUMN recurrence_pattern JSONB DEFAULT NULL;
ALTER TABLE tasks ADD COLUMN parent_task_id BIGINT DEFAULT NULL REFERENCES tasks(id) ON DELETE SET NULL;
CREATE INDEX idx_tasks_parent_task_id ON tasks(parent_task_id);
CREATE INDEX idx_tasks_scheduled_date ON tasks(scheduled_date);
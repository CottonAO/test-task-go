DROP INDEX IF EXISTS idx_tasks_scheduled_date;
DROP INDEX IF EXISTS idx_tasks_parent_task_id;
ALTER TABLE tasks DROP COLUMN IF EXISTS scheduled_date;
ALTER TABLE tasks DROP COLUMN IF EXISTS recurrence_type;
ALTER TABLE tasks DROP COLUMN IF EXISTS recurrence_pattern;
ALTER TABLE tasks DROP COLUMN IF EXISTS parent_task_id;
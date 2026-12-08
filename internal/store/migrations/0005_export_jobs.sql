-- 后台导出任务：文件落在本地目录，元数据可查询；不把大结果塞进同步请求。
CREATE TABLE IF NOT EXISTS export_jobs (
    id          bigserial PRIMARY KEY,
    created_at  timestamptz NOT NULL DEFAULT now(),
    created_by  text NOT NULL,
    kind        text NOT NULL CHECK (kind IN ('top','sessions','dns')),
    params      text NOT NULL DEFAULT '',
    status      text NOT NULL DEFAULT 'pending',
    filename    text,
    file_path   text,
    error       text,
    started_at  timestamptz,
    finished_at timestamptz
);
CREATE INDEX IF NOT EXISTS export_jobs_created_idx ON export_jobs (created_at DESC);

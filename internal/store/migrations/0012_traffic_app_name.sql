-- 兼容 0001 历史列名 appname/appcname：新契约统一写 app_name/app_name_zh。
ALTER TABLE traffic_events
    ADD COLUMN IF NOT EXISTS app_name text,
    ADD COLUMN IF NOT EXISTS app_name_zh text;

UPDATE traffic_events
   SET app_name = COALESCE(NULLIF(app_name,''), appname),
       app_name_zh = COALESCE(NULLIF(app_name_zh,''), appcname)
 WHERE (app_name IS NULL AND appname IS NOT NULL)
    OR (app_name_zh IS NULL AND appcname IS NOT NULL);

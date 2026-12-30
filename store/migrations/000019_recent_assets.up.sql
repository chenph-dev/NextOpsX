-- 最近使用的资产 ID（逗号分隔，最近在前）。
ALTER TABLE ui_settings ADD COLUMN recent_assets TEXT NOT NULL DEFAULT '';

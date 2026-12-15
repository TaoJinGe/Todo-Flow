package db

// schemaV5PurgeTags 移除标签功能后的一次性清理：删除所有标签关联与标签本身，
// 并把仍按标签分组的清单回落到按分组（section），避免看板出现空列。
const schemaV5PurgeTags = `
DELETE FROM task_tags;
DELETE FROM tags;
UPDATE lists SET group_by = 'section' WHERE group_by = 'tag';
`

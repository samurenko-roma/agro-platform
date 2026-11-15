-- Удаляем только планы, созданные этой миграцией (по metadata.source = 'seed').
DELETE FROM cultivation.growing_plans
WHERE metadata->>'source' = 'seed';
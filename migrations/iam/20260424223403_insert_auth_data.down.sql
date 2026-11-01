-- Удаляем только те seed-данные, что вставили (по известным id),
-- чтобы не задеть реальные данные при откате.
DELETE FROM iam.memberships
WHERE id = '22222222-2222-2222-2222-222222222222';

DELETE FROM iam.organizations
WHERE id = '11111111-1111-1111-1111-111111111111';

DELETE FROM iam.users
WHERE id = '00000000-0000-0000-0000-000000000001';
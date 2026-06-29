-- Reverse: remove IAM admin permissions assignments and the permissions themselves

DELETE FROM auth.role_permissions
WHERE permission_id IN (
    SELECT id FROM auth.permissions WHERE permission_code IN (
        'iam:tenant.manage',
        'iam:subscription.manage',
        'iam:user.manage',
        'iam:role.manage',
        'iam:warehouse.manage'
    )
);

DELETE FROM auth.permissions
WHERE permission_code IN (
    'iam:tenant.manage',
    'iam:subscription.manage',
    'iam:user.manage',
    'iam:role.manage',
    'iam:warehouse.manage'
);

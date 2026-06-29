INSERT INTO integration.erp_types (type_code, type_name, description, is_active)
VALUES
    ('SAP_BUSINESS_ONE', 'SAP Business One', 'SAP Business One Service Layer adapter', TRUE),
    ('SAP_S4', 'SAP S/4HANA', 'SAP S/4HANA adapter reserved for future implementation', FALSE),
    ('ORACLE_ERP', 'Oracle ERP', 'Oracle ERP adapter reserved for future implementation', FALSE),
    ('MICROSOFT_DYNAMICS', 'Microsoft Dynamics', 'Microsoft Dynamics adapter reserved for future implementation', FALSE),
    ('ODOO', 'Odoo', 'Odoo adapter reserved for future implementation', FALSE),
    ('ACCURATE', 'Accurate', 'Accurate adapter reserved for future implementation', FALSE),
    ('CUSTOM_ERP', 'Custom ERP', 'Custom ERP adapter reserved for future implementation', FALSE)
ON CONFLICT (type_code) DO UPDATE
SET type_name = EXCLUDED.type_name,
    description = EXCLUDED.description,
    is_active = EXCLUDED.is_active;

UPDATE integration.erp_types
SET is_active = CASE WHEN type_code = 'SAP_BUSINESS_ONE' THEN TRUE ELSE FALSE END,
    description = CASE
        WHEN type_code = 'SAP_BUSINESS_ONE' THEN 'SAP Business One Service Layer adapter'
        ELSE REPLACE(description, 'adapter placeholder', 'adapter reserved for future implementation')
    END
WHERE type_code IN (
    'SAP_BUSINESS_ONE',
    'SAP_S4',
    'ORACLE_ERP',
    'MICROSOFT_DYNAMICS',
    'ODOO',
    'ACCURATE',
    'CUSTOM_ERP'
);

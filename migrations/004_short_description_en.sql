-- Краткие английские описания тематических карточек, до 50 символов.
-- Сохраняем описания, которые пользователь уже изменил.
UPDATE migration_methods AS methods
SET description_en = seed.description_en
FROM (VALUES
    ('Онлайн-миграция', 'Online data migration with minimal downtime.', 'Online data migration with minimal service downtime.'),
    ('Репликация данных', 'Continuous replication between data systems.', 'Continuous synchronization between source and target systems.'),
    ('Аудит и валидация', 'Migration audit and data validation.', 'Validation of migration strategy and transferred data quality.'),
    ('Потоковая миграция', 'Continuous data migration without downtime.', 'Gradual transfer of new records without stopping the source.'),
    ('Миграция без простоя', 'Data migration with no service downtime.', 'Switch to the target system after synchronizing changes.'),
    ('Синхронизация архивов', 'Archive transfer with data integrity checks.', 'Archive transfer with integrity checks for every data package.'),
    ('Проверка совместимости', 'Schema compatibility before data migration.', 'Assessment of schemas and formats before data migration.'),
    ('Архивная миграция', 'Archived data migration service.', 'Legacy data transfer from an archived information system.'),
    ('Офлайн-миграция', 'Offline batch migration during scheduled downtime.', 'Batch transfer of large data volumes during a downtime window.'),
    ('Гибридная миграция', 'Hybrid online and offline data migration.', 'Phased migration with offline loading of the base dataset.'),
    ('Физическая миграция', 'Data migration using physical storage devices.', 'Transfer of large datasets on secure physical storage devices.'),
    ('ETL-миграция', 'Data migration with ETL transformation.', 'Data transfer with format and schema transformation.'),
    ('Преобразование схемы', 'Database schema and field transformation.', 'Mapping and transformation of source database fields.'),
    ('Очистка данных', 'Data cleansing and duplicate removal.', 'Duplicate removal and normalization before data transfer.'),
    ('Миграция ЦОД', 'Data migration between data centers.', 'Data transfer between data centers and cloud regions.'),
    ('Планирование перехода', 'Planning data migration stages and milestones.', 'Planning migration stages and control checkpoints.'),
    ('Резервная площадка', 'Data replication to a disaster recovery site.', 'Data synchronization with a disaster recovery site.'),
    ('Тестовый перенос', 'Trial data migration before the main transfer.', 'Trial data transfer before the main migration run.'),
    ('Контроль качества', 'Quality checks on migrated data.', 'Comparison of migrated data with the original source.'),
    ('Проверка отката', 'Testing rollback after a migration failure.', 'Rollback verification after a failed migration attempt.'),
    ('Черновик инженерной миграции', 'Draft of an engineering migration method.', NULL),
    ('Черновик аналитической миграции', 'Draft of an analytical migration method.', NULL),
    ('Черновик архитектурной миграции', 'Draft of an architecture migration method.', NULL),
    ('Черновик проверки миграции', 'Draft of a migration verification method.', NULL)
) AS seed(title, description_en, previous_description)
WHERE methods.title = seed.title
  AND (methods.description_en IS NULL
       OR methods.description_en = seed.previous_description);

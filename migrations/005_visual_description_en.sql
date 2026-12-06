-- Визуально конкретные английские описания для SigLIP, до 50 символов.
-- Обновляем стандартные описания из предыдущей миграции, сохраняя пользовательские.
UPDATE migration_methods AS methods
SET description_en = seed.description_en
FROM (VALUES
    ('Физическая миграция', 'A portable USB hard drive for data transfer.', 'Data migration using physical storage devices.'),
    ('Потоковая миграция', 'Ethernet cables for continuous data transfer.', 'Continuous data migration without downtime.'),
    ('Репликация данных', 'Network switches linking replica servers.', 'Continuous replication between data systems.'),
    ('Аудит и валидация', 'Engineer checking migrated data on a laptop.', 'Migration audit and data validation.'),
    ('Миграция без простоя', 'Server racks kept online during data migration.', 'Data migration with no service downtime.'),
    ('Офлайн-миграция', 'Hard disk drives used for offline data transfer.', 'Offline batch migration during scheduled downtime.'),
    ('Резервная площадка', 'Backup servers and storage at a recovery site.', 'Data replication to a disaster recovery site.'),
    ('Гибридная миграция', 'Server racks and drives for hybrid data migration.', 'Hybrid online and offline data migration.'),
    ('Миграция ЦОД', 'Server racks and cabling in a data center.', 'Data migration between data centers.'),
    ('Синхронизация архивов', 'Backup tapes and hard drives for archive sync.', 'Archive transfer with data integrity checks.'),
    ('Контроль качества', 'Computer screens comparing source and copied data.', 'Quality checks on migrated data.'),
    ('Проверка совместимости', 'Laptop comparing database schemas before transfer.', 'Schema compatibility before data migration.'),
    ('Планирование перехода', 'Engineer planning server migration on a laptop.', 'Planning data migration stages and milestones.'),
    ('Преобразование схемы', 'Database tables on a screen during schema mapping.', 'Database schema and field transformation.'),
    ('Проверка отката', 'Backup hard drive for restoring migrated data.', 'Testing rollback after a migration failure.'),
    ('ETL-миграция', 'Laptop showing data tables for an ETL migration.', 'Data migration with ETL transformation.'),
    ('Тестовый перенос', 'Laptop testing a small database transfer.', 'Trial data migration before the main transfer.'),
    ('Очистка данных', 'Spreadsheet rows on a laptop for data cleaning.', 'Data cleansing and duplicate removal.')
) AS seed(title, description_en, previous_description)
WHERE methods.title = seed.title
  AND (methods.description_en IS NULL
       OR methods.description_en = seed.previous_description);

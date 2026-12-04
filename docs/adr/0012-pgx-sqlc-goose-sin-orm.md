# pgx + sqlc + goose, sin ORM

El acceso a Postgres usa **pgx** con queries escritas en SQL y tipadas con **sqlc**. Las migraciones se versionan con **goose** y van embebidas en el binario. No usamos un ORM como GORM porque tiende a filtrar tags y modelos de persistencia al dominio, y oculta SQL que aquí importa: las constraints UNIQUE que sostienen la idempotencia y el `UPDATE … RETURNING` de la Secuencia (ADR-0009).

El código generado por sqlc vive sólo en `adapters/pg` de cada feature, que traduce entre filas y entidades de dominio. El dominio no importa nada de sqlc ni de pgx.

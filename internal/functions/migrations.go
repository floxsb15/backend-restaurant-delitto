package functions

import (
    "backend-restaurant-delitto/internal/db"
)

// EnsurePedidoClienteOnDeleteSetNull makes sure the FK pedidos(id_cliente)->clientes(id)
// exists with ON DELETE SET NULL in Postgres. It drops any existing FK on that column
// and recreates it with the desired behavior.
func EnsurePedidoClienteOnDeleteSetNull() error {
    // Find existing FK constraints on pedidos referencing clientes via id_cliente
    type row struct{ Conname string }
    var rows []row
    q := `
        SELECT c.conname AS conname
        FROM pg_constraint c
        JOIN pg_class t ON c.conrelid = t.oid
        JOIN pg_namespace n ON n.oid = t.relnamespace
        WHERE c.contype = 'f'
          AND t.relname = 'pedidos'
          AND pg_get_constraintdef(c.oid) LIKE '%FOREIGN KEY (id_cliente)%REFERENCES clientes(id)%'
    `
    if err := db.GDB.Raw(q).Scan(&rows).Error; err != nil { return err }

    // Drop all matched constraints (if any)
    for _, r := range rows {
        if r.Conname == "" { continue }
        if err := db.GDB.Exec(`ALTER TABLE pedidos DROP CONSTRAINT IF EXISTS ` + r.Conname).Error; err != nil {
            return err
        }
    }

    // Create the desired constraint name; skip if already present
    var cnt struct{ Count int64 }
    if err := db.GDB.Raw(
        `SELECT COUNT(1) as count FROM pg_constraint WHERE conname = 'fk_pedidos_id_cliente'`,
    ).Scan(&cnt).Error; err != nil { cnt.Count = 0 }
    if cnt.Count == 0 {
        if err := db.GDB.Exec(
            `ALTER TABLE pedidos ADD CONSTRAINT fk_pedidos_id_cliente FOREIGN KEY (id_cliente) REFERENCES clientes(id) ON DELETE SET NULL`,
        ).Error; err != nil {
            return err
        }
    }
    return nil
}

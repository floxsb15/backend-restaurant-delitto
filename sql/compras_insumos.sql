-- Tablas para compras de insumos

create table if not exists compras_insumos (
  id serial primary key,
  fecha timestamp not null default now(),
  total integer not null,
  id_proveedor integer not null references proveedores(id),
  created_at timestamp default now(),
  updated_at timestamp default now()
);

create table if not exists detalle_compras_insumos (
  id serial primary key,
  id_compra integer not null references compras_insumos(id) on delete cascade,
  id_insumo integer not null references insumos(id),
  cantidad numeric not null,
  precio_unitario integer not null
);


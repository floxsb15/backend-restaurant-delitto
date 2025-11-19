package querys

var ComprasInsumos = `
    select c.id,
           c.fecha,
           c.total,
           c.metodo_pago,
           c.id_proveedor,
           p.nombre as nombre_proveedor,
           coalesce(count(d.id),0) as items,
           coalesce(string_agg(distinct i.nombre, ', '), '') as productos
    from compras_insumos c
    left join proveedores p on p.id = c.id_proveedor
    left join detalle_compras_insumos d on d.id_compra = c.id
    left join insumos i on i.id = d.id_insumo
    group by c.id, p.nombre
    order by c.id desc;`

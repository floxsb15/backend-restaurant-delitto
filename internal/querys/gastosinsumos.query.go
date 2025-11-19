package querys

var GastosInsumosRango = `
-- Reporte de gastos de insumos basado en compras y precio de reventa configurado
select
    i.id,
    i.nombre,
    i.tipo_compra,
    coalesce(comp.cantidad, 0) as cantidad,
    coalesce(comp.costo_total, 0) as costo_total,
    coalesce(i.precio_reventa, 0) as precio_reventa_unit,
    case when coalesce(comp.cantidad, 0) > 0 then (coalesce(comp.costo_total, 0) / coalesce(comp.cantidad, 0)) else 0 end as precio_compra_unit,
    case when i.tipo_compra = 'PRODUCTOS' then (coalesce(comp.cantidad, 0) * coalesce(i.precio_reventa, 0)) else 0 end as precio_total,
    case when i.tipo_compra = 'PRODUCTOS' then ((coalesce(comp.cantidad, 0) * coalesce(i.precio_reventa, 0)) - coalesce(comp.costo_total, 0)) else 0 end as ganancia
from insumos i
left join (
    select d.id_insumo,
           sum(d.cantidad) as cantidad,
           sum(d.cantidad * d.precio_unitario) as costo_total
    from compras_insumos c
    join detalle_compras_insumos d on d.id_compra = c.id
    where c.fecha between ? and ?
    group by d.id_insumo
 ) comp on comp.id_insumo = i.id
where comp.cantidad is not null
order by ganancia desc, i.nombre asc;`

// Serie de gastos de insumos agregados por día en un rango
var GastosInsumosSeriePorDia = `
select 
    to_char(date(c.fecha), 'YYYY-MM-DD') as day,
    sum(d.cantidad * d.precio_unitario) as total
from compras_insumos c
join detalle_compras_insumos d on d.id_compra = c.id
where date(c.fecha) between ? and ?
group by to_char(date(c.fecha), 'YYYY-MM-DD')
order by day asc;`

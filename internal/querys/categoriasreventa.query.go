package querys

var CategoriasReventa = `
	select id, nombre, descripcion,
		case when estado 
		then 'Activo'
		else 'Inactivo'
		end as estado
	from categoria_reventa
	order by id asc;`

var CategoriaReventaByID = `
	select
		id, nombre, descripcion, 
		case
			when estado then 'Activo'
			else 'Inactivo'
		end as estado
	from categoria_reventa
	where id = ?
	limit 1;`


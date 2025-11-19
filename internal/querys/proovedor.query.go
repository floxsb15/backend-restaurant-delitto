package querys

var Proovedor = `
	select 
		pro.id, 
		pro.tipo_proveedor,
		pro.nombre, 
		pro.telefono,
		pro.correo,
		pro.direccion,
		pro.ci,
		pro.nit,
		pro.nombre_encargado,
		pro.estado
	from proveedores as pro
	where pro.id = ?
	limit 1;`

var Proovedores = `
	select 
		pro.id, 
		pro.tipo_proveedor,
		pro.nombre, 
		pro.telefono,
		pro.correo,
		pro.direccion,
		pro.ci,
		pro.nit,
		pro.nombre_encargado,
		pro.estado
	from proveedores as pro
	ORDER BY pro.id asc;`

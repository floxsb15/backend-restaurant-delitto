package querys

var ClienteByID = `
	select 
		c.id,
		c.nombre,
		c.razon_social,
		c.email,
		c.telefono,
		COALESCE(c.nit, '') as nit
	from clientes as c
	where c.id = ?
	limit 1;`

var Clientes = `
	select 
		c.id,
		c.nombre,
		c.razon_social,
		c.email,
		c.telefono,
		COALESCE(c.nit, '') as nit
	from clientes as c
	order by c.id asc;`

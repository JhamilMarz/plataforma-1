-- Si un super admin pierde su segundo factor, su cuenta en el proveedor de
-- identidad se crea de nuevo y cambia de id.
GRANT UPDATE (sujeto) ON plataforma.identidad TO plataforma_app;

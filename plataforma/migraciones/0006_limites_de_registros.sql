-- Lo que limita a un negocio activo son los movimientos del mes. Los registros
-- se acumulan siempre: con los topes anteriores, una tienda llenaba el suyo en
-- semanas. No toca una cantidad que ya se cambió en el panel.
UPDATE plataforma.plan p SET registros = n.despues
FROM (VALUES ('demo', 2000, 20000), ('basico', 20000, 250000), ('pro', 200000, 1000000)) n (id, antes, despues)
WHERE p.id = n.id AND p.registros = n.antes;

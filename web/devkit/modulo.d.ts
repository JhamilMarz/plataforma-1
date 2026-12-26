// vite.config.ts apunta @modulo a modulos/$MOD/ui/index.ts.
declare module '@modulo' {
  const modulo: import('@plataforma/ui').DefinicionModulo
  export default modulo
}

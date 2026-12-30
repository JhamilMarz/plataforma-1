/** Fallo de la API, con un mensaje listo para mostrar. */
export class ErrorApi extends Error {
  constructor(
    readonly estado: number,
    readonly codigo: string,
    mensaje: string,
    /** Mensajes por campo del formulario. */
    readonly campos: Record<string, string> = {},
  ) {
    super(mensaje)
  }
}

export interface Api {
  get<T>(ruta: string, consulta?: Record<string, string | number | null | undefined>): Promise<T>
  post<T>(ruta: string, cuerpo: unknown): Promise<T>
  put<T>(ruta: string, cuerpo: unknown): Promise<T>
  delete(ruta: string): Promise<void>
  /** Envía un archivo tal cual, por POST. alAvanzar recibe de 0 a 1. */
  subir<T>(ruta: string, archivo: Blob, alAvanzar?: (parte: number) => void): Promise<T>
  /** Dirección completa, para el src de una imagen o un audio. */
  url(ruta: string): string
}

const sinConexion = () => new ErrorApi(0, 'sin_conexion', 'No hay conexión con el servidor. Revisa tu internet e intenta de nuevo.')

/** Convierte la respuesta, ya leída, en datos o en ErrorApi. */
function resolver<T>(estado: number, datos: any): T {
  if (estado === 204) return undefined as T
  if (estado >= 200 && estado < 300 && datos !== null) return datos
  const e = datos?.error
  // La plataforma lo escucha para volver a pedir el ingreso.
  if (e?.codigo === 'sin_sesion') dispatchEvent(new Event('sin-sesion'))
  // El marco lo escucha para actualizar el menú: pudo cambiar el acceso.
  if (e?.codigo === 'sin_acceso') dispatchEvent(new Event('sin-acceso'))
  throw new ErrorApi(estado, e?.codigo ?? 'desconocido', e?.mensaje ?? 'El servidor no respondió bien. Intenta de nuevo.', e?.campos)
}

export function crearApi(base: string): Api {
  async function pedir<T>(metodo: string, ruta: string, cuerpo?: unknown): Promise<T> {
    let r: Response
    try {
      r = await fetch(base + ruta, {
        method: metodo,
        ...(cuerpo === undefined
          ? {}
          : { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(cuerpo) }),
      })
    } catch {
      throw sinConexion()
    }
    return resolver<T>(r.status, r.status === 204 ? null : await r.json().catch(() => null))
  }
  // Con XMLHttpRequest, porque fetch no informa cuánto se ha enviado.
  function subir<T>(ruta: string, archivo: Blob, alAvanzar?: (parte: number) => void): Promise<T> {
    return new Promise((bien, mal) => {
      const x = new XMLHttpRequest()
      x.open('POST', base + ruta)
      x.setRequestHeader('Content-Type', 'application/octet-stream')
      x.upload.onprogress = (e) => e.lengthComputable && alAvanzar?.(e.loaded / e.total)
      x.onerror = x.onabort = () => mal(sinConexion())
      x.onload = () => {
        let datos = null
        try { datos = JSON.parse(x.responseText) } catch { /* lo informa resolver */ }
        try { bien(resolver<T>(x.status, datos)) } catch (e) { mal(e) }
      }
      x.send(archivo)
    })
  }
  return {
    get(ruta, consulta = {}) {
      const q = new URLSearchParams()
      for (const [k, v] of Object.entries(consulta)) if (v != null && v !== '') q.set(k, String(v))
      return pedir('GET', q.size ? `${ruta}?${q}` : ruta)
    },
    post: (ruta, cuerpo) => pedir('POST', ruta, cuerpo),
    put: (ruta, cuerpo) => pedir('PUT', ruta, cuerpo),
    delete: (ruta) => pedir('DELETE', ruta),
    subir,
    url: (ruta) => base + ruta,
  }
}

/** Convierte cualquier fallo en ErrorApi, para mostrarlo sin más casos. */
export function comoError(e: unknown): ErrorApi {
  return e instanceof ErrorApi ? e : new ErrorApi(0, 'inesperado', 'Algo falló en esta pantalla. Recárgala e intenta de nuevo.')
}

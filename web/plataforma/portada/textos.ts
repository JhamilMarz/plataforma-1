// Todo lo que se lee en la portada. Al agregar un texto, el tipo obliga a
// escribirlo en los tres idiomas. No van aquí precios, clientes ni cifras que
// no sean ciertos.
export const idiomas = ['es', 'pt', 'en'] as const
export type Idioma = (typeof idiomas)[number]

type Parte = { titulo: string; texto: string }
type Seccion = { titulo: string; texto: string }

export interface Textos {
  codigo: string
  nombre: string
  descripcion: string
  saltar: string
  elegirIdioma: string
  entrar: string
  empezar: string
  verSistemas: string
  menu: { sistemas: string; cuenta: string; seguridad: string; planes: string }
  inicio: Parte
  sistemas: Seccion & { lista: Record<'dentista' | 'inventario' | 'crm', Parte & { pasos: string[] }> }
  cuenta: Seccion & { lista: Record<'empresas' | 'roles' | 'aparatos', Parte> }
  seguridad: Seccion & { lista: Parte[] }
  planes: Seccion & { lista: Parte[]; nota: string }
  preguntas: { titulo: string; lista: Parte[] }
  licencias: string
}

export const textos: Record<Idioma, Textos> = {
  es: {
    codigo: 'es',
    nombre: 'Español',
    descripcion: 'Sistemas sencillos para consultorios dentales, tiendas y equipos de ventas de toda América. Una sola cuenta para todos.',
    saltar: 'Ir al contenido',
    elegirIdioma: 'Idioma',
    entrar: 'Entrar',
    empezar: 'Empezar',
    verSistemas: 'Ver los sistemas',
    menu: { sistemas: 'Sistemas', cuenta: 'Una cuenta', seguridad: 'Seguridad', planes: 'Planes' },
    inicio: {
      titulo: 'Maneja tu negocio sin enredos',
      texto: 'Sistemas sencillos para consultorios, tiendas y equipos de ventas de toda América.',
    },
    sistemas: {
      titulo: 'Un sistema para cada negocio',
      texto: 'Cada uno sigue el trabajo de todos los días, de principio a fin y con pocos clics.',
      lista: {
        dentista: {
          titulo: 'Consultorio dental',
          texto: 'La agenda, el historial de cada paciente y la caja en un mismo lugar.',
          pasos: ['Cita', 'Ficha e historial', 'Odontograma', 'Presupuesto', 'Tratamiento', 'Pago'],
        },
        inventario: {
          titulo: 'Inventario',
          texto: 'Sabes qué tienes, qué se vendió y qué hace falta comprar.',
          pasos: ['Producto', 'Compra', 'Entrada', 'Venta', 'Salida', 'Aviso de poco stock'],
        },
        crm: {
          titulo: 'Clientes y ventas',
          texto: 'Ninguna venta se enfría por falta de seguimiento, y tu equipo sabe qué le toca.',
          pasos: ['Contacto', 'Oportunidad', 'Seguimiento', 'Cotización', 'Venta'],
        },
      },
    },
    cuenta: {
      titulo: 'Una sola cuenta para todo',
      texto: 'Entras una vez y pasas de un negocio a otro sin volver a escribir tu contraseña.',
      lista: {
        empresas: { titulo: 'Varias empresas', texto: 'Si trabajas en más de una, las ves todas al entrar.' },
        roles: { titulo: 'Cada quien ve lo suyo', texto: 'Tú decides qué puede hacer cada persona de tu equipo.' },
        aparatos: { titulo: 'En cualquier pantalla', texto: 'Funciona en el navegador del celular, la tablet o la computadora.' },
      },
    },
    seguridad: {
      titulo: 'Tus datos son de tu empresa',
      texto: 'Así los cuidamos.',
      lista: [
        { titulo: 'Separados de los demás', texto: 'La base de datos impide que una empresa lea la información de otra.' },
        { titulo: 'No los miramos a escondidas', texto: 'Para darte soporte abrimos un acceso con motivo, de una hora y solo de lectura. Tu empresa lo ve.' },
        { titulo: 'Solo entra quien invitas', texto: 'Cada persona usa su propia cuenta, y le quitas el acceso cuando quieras.' },
      ],
    },
    planes: {
      titulo: 'Planes que crecen contigo',
      texto: 'El sistema es el mismo en todos. Cambia cuánto puedes usar.',
      lista: [
        { titulo: 'Demo', texto: '14 días para probarlo con tu propia cuenta.' },
        { titulo: 'Básico', texto: 'Para un negocio pequeño que empieza a ordenarse.' },
        { titulo: 'Pro', texto: 'Para un negocio con más personas y sucursales.' },
        { titulo: 'A medida', texto: 'Para una empresa grande. Conversamos lo que necesitas.' },
      ],
      nota: 'Todavía no publicamos los precios. Cada plan tendrá límites claros, y verás en porcentaje cuánto llevas usado.',
    },
    preguntas: {
      titulo: 'Preguntas frecuentes',
      lista: [
        { titulo: '¿Ya puedo usarlo?', texto: 'Sí. Registras tu empresa, eliges los sistemas y pruebas 14 días sin tarjeta. Si trabajas en una empresa que ya lo usa, pide que te inviten.' },
        { titulo: '¿Tengo que instalar algo?', texto: 'No. Se abre en el navegador, como cualquier página.' },
        { titulo: '¿En qué idiomas está?', texto: 'Esta página está en español, portugués e inglés. Por dentro, el sistema está por ahora en español.' },
      ],
    },
    licencias: 'Licencias',
  },
  pt: {
    codigo: 'pt-BR',
    nombre: 'Português',
    descripcion: 'Sistemas simples para consultórios odontológicos, lojas e equipes de vendas de toda a América. Uma única conta para todos.',
    saltar: 'Ir para o conteúdo',
    elegirIdioma: 'Idioma',
    entrar: 'Entrar',
    empezar: 'Começar',
    verSistemas: 'Ver os sistemas',
    menu: { sistemas: 'Sistemas', cuenta: 'Uma conta', seguridad: 'Segurança', planes: 'Planos' },
    inicio: {
      titulo: 'Cuide do seu negócio sem complicação',
      texto: 'Sistemas simples para consultórios, lojas e equipes de vendas de toda a América.',
    },
    sistemas: {
      titulo: 'Um sistema para cada negócio',
      texto: 'Cada um acompanha o trabalho do dia a dia, do começo ao fim e com poucos cliques.',
      lista: {
        dentista: {
          titulo: 'Consultório odontológico',
          texto: 'A agenda, o histórico de cada paciente e o caixa em um só lugar.',
          pasos: ['Consulta', 'Ficha e histórico', 'Odontograma', 'Orçamento', 'Tratamento', 'Pagamento'],
        },
        inventario: {
          titulo: 'Estoque',
          texto: 'Você sabe o que tem, o que vendeu e o que precisa comprar.',
          pasos: ['Produto', 'Compra', 'Entrada', 'Venda', 'Saída', 'Aviso de estoque baixo'],
        },
        crm: {
          titulo: 'Clientes e vendas',
          texto: 'Nenhuma venda esfria por falta de acompanhamento, e sua equipe sabe o que fazer.',
          pasos: ['Contato', 'Oportunidade', 'Acompanhamento', 'Proposta', 'Venda'],
        },
      },
    },
    cuenta: {
      titulo: 'Uma única conta para tudo',
      texto: 'Você entra uma vez e passa de um negócio para outro sem digitar a senha de novo.',
      lista: {
        empresas: { titulo: 'Várias empresas', texto: 'Se você trabalha em mais de uma, vê todas ao entrar.' },
        roles: { titulo: 'Cada um vê o que é seu', texto: 'Você decide o que cada pessoa da equipe pode fazer.' },
        aparatos: { titulo: 'Em qualquer tela', texto: 'Funciona no navegador do celular, do tablet ou do computador.' },
      },
    },
    seguridad: {
      titulo: 'Seus dados são da sua empresa',
      texto: 'É assim que cuidamos deles.',
      lista: [
        { titulo: 'Separados dos demais', texto: 'O banco de dados impede que uma empresa leia as informações de outra.' },
        { titulo: 'Não olhamos às escondidas', texto: 'Para dar suporte, abrimos um acesso com motivo, de uma hora e somente leitura. Sua empresa vê.' },
        { titulo: 'Só entra quem você convida', texto: 'Cada pessoa usa a própria conta, e você retira o acesso quando quiser.' },
      ],
    },
    planes: {
      titulo: 'Planos que crescem com você',
      texto: 'O sistema é o mesmo em todos. Muda o quanto você pode usar.',
      lista: [
        { titulo: 'Demo', texto: '14 dias para testar com sua própria conta.' },
        { titulo: 'Básico', texto: 'Para um negócio pequeno que começa a se organizar.' },
        { titulo: 'Pro', texto: 'Para um negócio com mais pessoas e filiais.' },
        { titulo: 'Sob medida', texto: 'Para uma empresa grande. Conversamos sobre o que você precisa.' },
      ],
      nota: 'Ainda não publicamos os preços. Cada plano terá limites claros, e você verá em porcentagem quanto já usou.',
    },
    preguntas: {
      titulo: 'Perguntas frequentes',
      lista: [
        { titulo: 'Já posso usar?', texto: 'Sim. Você cadastra sua empresa, escolhe os sistemas e testa por 14 dias sem cartão. Se trabalha em uma empresa que já usa, peça um convite.' },
        { titulo: 'Preciso instalar alguma coisa?', texto: 'Não. Abre no navegador, como qualquer página.' },
        { titulo: 'Em quais idiomas está?', texto: 'Esta página está em português, espanhol e inglês. Por dentro, o sistema está por enquanto em espanhol.' },
      ],
    },
    licencias: 'Licenças',
  },
  en: {
    codigo: 'en',
    nombre: 'English',
    descripcion: 'Simple systems for dental offices, stores and sales teams across the Americas. One account for all of them.',
    saltar: 'Skip to content',
    elegirIdioma: 'Language',
    entrar: 'Sign in',
    empezar: 'Get started',
    verSistemas: 'See the systems',
    menu: { sistemas: 'Systems', cuenta: 'One account', seguridad: 'Security', planes: 'Plans' },
    inicio: {
      titulo: 'Run your business without the hassle',
      texto: 'Simple systems for dental offices, stores and sales teams across the Americas.',
    },
    sistemas: {
      titulo: 'A system for each business',
      texto: 'Each one follows your everyday work from start to finish, in just a few clicks.',
      lista: {
        dentista: {
          titulo: 'Dental office',
          texto: 'Your schedule, patient records and cash register in one place.',
          pasos: ['Appointment', 'Patient record', 'Dental chart', 'Estimate', 'Treatment', 'Payment'],
        },
        inventario: {
          titulo: 'Inventory',
          texto: 'Know what you have, what you sold and what you need to buy.',
          pasos: ['Product', 'Purchase', 'Stock in', 'Sale', 'Stock out', 'Low stock alert'],
        },
        crm: {
          titulo: 'Customers and sales',
          texto: 'No sale goes cold for lack of follow-up, and your team knows what to do next.',
          pasos: ['Contact', 'Opportunity', 'Follow-up', 'Quote', 'Sale'],
        },
      },
    },
    cuenta: {
      titulo: 'One account for everything',
      texto: 'Sign in once and move between businesses without typing your password again.',
      lista: {
        empresas: { titulo: 'Several companies', texto: 'If you work at more than one, you see them all when you sign in.' },
        roles: { titulo: 'Everyone sees what they need', texto: 'You decide what each person on your team can do.' },
        aparatos: { titulo: 'On any screen', texto: 'It works in the browser on your phone, tablet or computer.' },
      },
    },
    seguridad: {
      titulo: 'Your data belongs to your company',
      texto: 'Here is how we look after it.',
      lista: [
        { titulo: 'Kept apart from everyone else', texto: 'The database prevents one company from reading another company’s information.' },
        { titulo: 'No looking behind your back', texto: 'To support you, we open a one-hour, read-only access with a stated reason. Your company can see it.' },
        { titulo: 'Only people you invite', texto: 'Each person has their own account, and you can remove access at any time.' },
      ],
    },
    planes: {
      titulo: 'Plans that grow with you',
      texto: 'The system is the same in every plan. What changes is how much you can use.',
      lista: [
        { titulo: 'Demo', texto: '14 days to try it with your own account.' },
        { titulo: 'Basic', texto: 'For a small business getting organized.' },
        { titulo: 'Pro', texto: 'For a business with more people and locations.' },
        { titulo: 'Custom', texto: 'For a large company. We talk through what you need.' },
      ],
      nota: 'Prices are not published yet. Each plan will have clear limits, and you will see the percentage you have used.',
    },
    preguntas: {
      titulo: 'Frequently asked questions',
      lista: [
        { titulo: 'Can I use it yet?', texto: 'Yes. Register your company, choose your systems and try them for 14 days, no card needed. If your company already uses it, ask for an invitation.' },
        { titulo: 'Do I have to install anything?', texto: 'No. It opens in your browser, like any other page.' },
        { titulo: 'Which languages does it support?', texto: 'This page is in English, Spanish and Portuguese. Inside, the system is in Spanish for now.' },
      ],
    },
    licencias: 'Licenses',
  },
}

/** Traços em uma tela de 24 por 24. */
export const desenhosDosIcones = {
  inicio: 'M4 11l8-7 8 7v9h-5v-6H9v6H4z',
  busca: 'M10.5 17a6.5 6.5 0 1 0 0-13 6.5 6.5 0 0 0 0 13zM15.5 15.5L20 20',
  roupa: 'M9 4L3 7l2 5 2-1v9h10v-9l2 1 2-5-6-3a3 3 0 0 1-6 0z',
  loja: 'M4 10v10h16V10M3 9l2-5h14l2 5a3 3 0 0 1-6 0 3 3 0 0 1-6 0 3 3 0 0 1-6 0zM10 20v-6h4v6',
  coracao: 'M12 20S4 15 4 9a4.2 4.2 0 0 1 8-1.8A4.2 4.2 0 0 1 20 9c0 6-8 11-8 11z',
  campanha: 'M4 10v4h3l9 5V5l-9 5zM19 9.5a4 4 0 0 1 0 5M8 14.5V20h3v-4',
  pessoa: 'M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM4 20c0-3.3 3.6-5 8-5s8 1.7 8 5',
  menu: 'M4 7h16M4 12h16M4 17h16',
  filtros: 'M4 7h16M7 12h10M10 17h4',
  fechar: 'M6 6l12 12M18 6L6 18',
  whatsapp: 'M4 20l1.3-4A8 8 0 1 1 8.5 19z',
}

export type NomeIcone = keyof typeof desenhosDosIcones

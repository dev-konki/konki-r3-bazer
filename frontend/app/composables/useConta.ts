export interface ContaDeCliente { nome: string, email: string }

/** Quem entrou como cliente. Vem pronto do servidor, em cada página montada. */
export const useConta = () => useState<ContaDeCliente | null>('conta', () => null)

package database

// Hoje é a data no Brasil, em SQL. O servidor do banco usa UTC, que vira o dia três horas antes.
const Hoje = `(now() AT TIME ZONE 'America/Sao_Paulo')::date`

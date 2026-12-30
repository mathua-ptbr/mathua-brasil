# Troca de Chaves Diffie-Hellman

## Valores Públicos e Privados

A troca de chaves Diffie-Hellman permite que duas partes cheguem a um acordo sobre um segredo compartilhado por meio de um canal público. Elas concordam com um primo grande p e um gerador g módulo p. Cada parte escolhe um expoente privado, publica g elevado a esse expoente módulo p e mantém o expoente em segredo.

## O Segredo Compartilhado

O segredo compartilhado é o valor público da outra parte elevado ao próprio expoente privado. Ambos os lados calculam o mesmo número porque a exponenciação é comutativa: g elevado a a b é igual a g elevado a b a módulo p. Um interceptador vê g, p, g elevado a a e g elevado a b, e recuperar o segredo exige resolver um problema de logaritmo discreto.

## Escolha dos Parâmetros

A segurança depende de escolher p e g com cuidado e de manter os expoentes privados em segredo. Parâmetros pequenos são adequados para ilustrar a aritmética, mas não oferecem segurança alguma. Implementações reais usam primos grandes, expoentes efêmeros e mensagens autenticadas, de modo que um atacante ativo não consiga substituir os valores públicos.

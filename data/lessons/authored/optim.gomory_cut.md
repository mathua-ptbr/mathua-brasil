# Cortes de Gomory

Um corte de Gomory é derivado de uma linha do quadro simplex ótimo. Ele remove a solução fracionária atual sem cortar nenhum ponto inteiro, de modo que fortalece a relaxação exatamente onde ela é fraca.

## A derivação

O quadro expressa uma variável básica como uma parte inteira mais uma parte fracionária das variáveis não básicas. Um lado direito fracionário força um argumento de arredondamento, e a desigualdade resultante vale para todo ponto inteiro.

## A separação

Cada variável básica fracionária gera um corte candidato, de modo que um nó pode gerar vários. Escolher o corte mais profundo é uma heurística que se correlaciona com a melhoria do limitante.

## Cuidado numérico

Os coeficientes de cortes repetidos crescem e o quadro torna-se mal condicionado. Os solucionadores modernos limitam as rodadas de cortes e removem cortes que já não são úteis, o que mantém a base estável.

Para verificar sua compreensão, leia uma linha do quadro, tome cada variável básica fracionária e limite as rodadas de cortes.

Um corte de Gomory é um argumento de arredondamento lido diretamente do quadro, e sua fraqueza é o crescimento numérico, e não uma falta de validade.

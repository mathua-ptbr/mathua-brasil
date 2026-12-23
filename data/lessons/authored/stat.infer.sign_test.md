# O teste dos sinais

O teste dos sinais compara observações emparelhadas contando quantas diferenças são positivas, ignorando seus tamanhos.

## Sinais das diferenças

Subtraia uma medição da outra em cada par e registre apenas se a diferença é positiva, negativa ou nula. Para dez pares com diferenças 3, menos 1, 4, 2, menos 2, 5, 1, 3, 2 e 6, há 8 sinais positivos e 2 sinais negativos. As magnitudes 6 e 1 contam o mesmo, o que é ao mesmo tempo o preço e a proteção do método.

## A estatística do teste

Sob a hipótese nula, cada diferença não nula tem a mesma probabilidade de ser positiva ou negativa, então a contagem de positivos é binomial com n igual ao número de diferenças não nulas e \(p=0,5\). A estatística é essa contagem; o valor-p é a probabilidade de uma divisão pelo menos tão desigual. Com 8 positivos em 10, o valor-p unilateral é \((45 + 10 + 1)/1024 = 56/1024\), aproximadamente 0,055.

## Uma contagem resolvida

Os zeros são descartados antes da contagem, então 12 pares com um zero deixam 11 testes. Se 9 de 11 forem positivos, o valor-p unilateral é \((55 + 11 + 1)/2048 = 67/2048\), aproximadamente 0,033, o que é significativo ao nível de 5 por cento, enquanto 8 de 11 dá \((165 + 55 + 11 + 1)/2048 = 232/2048\), aproximadamente 0,113, o que não é.

O teste dos sinais é o mais fraco dos testes emparelhados e o mais robusto, por isso é a escolha certa quando as diferenças são ordinais ou sua distribuição é desconhecida.

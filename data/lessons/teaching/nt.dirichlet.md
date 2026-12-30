# Teorema de Dirichlet sobre Progressões Aritméticas

**Teorema de Dirichlet:** A progressão \(a, a+m, a+2m\), e assim por diante, contém infinitos primos exatamente quando \(a\) e \(m\) são coprimos. A demonstração estuda as somas de caracteres \(L(s,\chi)\) módulo \(m\) e o fato de não se anularem em \(s = 1\).

## Resolvido: primos 1 módulo 4

Tome \(a = 1\), \(m = 4\) com \(\gcd(1,4) = 1\):
1. A progressão é 1, 5, 9, 13, 17, 21, 29, e assim por diante.
2. Primos aparecem ao longo dela: 5, 13, 17, 29 são todos 1 módulo 4.
3. Dirichlet garante que isso nunca para: infinitos primos ficam nessa faixa.

Assim, a coprimalidade abre a faixa, e o teorema diz que o tráfego nunca termina.

## Resolvido: a faixa par falha

Tome \(a = 2\), \(m = 2\) com \(\gcd(2,2) = 2\):
1. A progressão é 2, 4, 6, 8, e assim por diante: todo termo é par.
2. O único primo par é o próprio 2, aparecendo uma vez no início.
3. Nenhum teorema pode ajudar: o divisor comum 2 bloqueia todo termo posterior.

Assim, a hipótese de coprimalidade é essencial: compartilhar um fator estrangula a progressão a uma quantidade finita de primos.

## Resolvido: primos 3 módulo 4

Tome \(a = 3\), \(m = 4\) com \(\gcd(3,4) = 1\):
1. A progressão é 3, 7, 11, 15, 19, 23, e assim por diante.
2. Os primos 3, 7, 11, 19, 23 aparecem; 15 se fatora como \(3 \cdot 5\).
3. Novamente infinitos: argumentos no estilo de Euclides mostram este caso diretamente, e Dirichlet cobre toda faixa coprima de forma uniforme.

Assim, 3 módulo 4 se comporta como 1 módulo 4: faixas coprimas sempre fornecem infinitos primos.

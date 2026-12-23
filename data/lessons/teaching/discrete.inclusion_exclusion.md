# Princípio da inclusão-exclusão

**Inclusão-exclusão:** $|\cup A_i|=\sum|A_i|-\sum|A_i\cap A_j|+\sum|A_i\cap A_j\cap A_k|-\cdots$, alternando sobre as interseções. Somar os conjuntos conta as sobreposições duas vezes; subtrair as interseções dois a dois corrige em excesso as sobreposições triplas, e assim por diante.

## Resolvido: dois conjuntos

Tome $|A|=3$, $|B|=4$, $|A\cap B|=1$:
1. Somar as contagens dá $3+4=7$, mas o elemento compartilhado foi contado duas vezes.
2. Subtraia a sobreposição uma vez: $7-1=6$.
3. Verificação: 2 elementos só em $A$, 3 só em $B$, 1 compartilhado, $2+3+1=6$.

Logo $|A\cup B|=|A|+|B|-|A\cap B|$ corrige exatamente a contagem dupla.

## Resolvido: inteiros até 10 coprimos com 6

Conte os $n\le10$ divisíveis nem por 2 nem por 3:
1. Múltiplos de 2: $\lfloor10/2\rfloor=5$; de 3: $\lfloor10/3\rfloor=3$; de ambos, isto é, de 6: $\lfloor10/6\rfloor=1$.
2. Crivo: $10-5-3+1=3$.
3. Os sobreviventes são 1, 5, 7, de fato 3 números.

Assim, cada condição de divisibilidade remove seus múltiplos e a sobreposição é adicionada de volta uma vez.

## Três conjuntos e desarranjos

Para três conjuntos há 3 termos simples, 3 pares e 1 triplo: 7 termos com sinais $+,-,+$. Os desarranjos contam as permutações de $n$ sem ponto fixo, peneirando cada $A_i$ (as permutações que fixam $i$): $!n=n!\sum_{k=0}^n(-1)^k/k!$. Em geral, as uniões se tornam somas alternadas sobre todas as interseções não vazias.

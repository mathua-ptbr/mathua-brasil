# Relações, Equivalência e Partições

**Relação:** Um subconjunto $R\subseteq A\times A$. É uma **relação de equivalência** quando é reflexiva ($(a,a)\in R$ para todo $a$), simétrica ($(a,b)\in R\Rightarrow(b,a)\in R$) e transitiva ($(a,b),(b,c)\in R\Rightarrow(a,c)\in R$). Cada $a$ define então uma classe $[a]=\{b:(a,b)\in R\}$, e classes distintas são disjuntas e cobrem $A$: uma partição.

## Resolvido: uma propriedade pode falhar

Teste $R=\{(1,1),(2,2),(1,2)\}$ em $\{1,2\}$:
1. Reflexiva: ambos os laços $(1,1)$ e $(2,2)$ estão presentes, então sim.
2. Simétrica: $(1,2)$ está presente, mas $(2,1)$ está faltando, então não.
3. Uma falha é suficiente: $R$ não é uma relação de equivalência e não define nenhuma partição.

Portanto, as três propriedades devem ser verificadas independentemente; duas de três não garante nada.

## Resolvido: congruência módulo 3

Teste $R=\{(a,b):a\equiv b\pmod 3\}$ em $\mathbb Z$:
1. Reflexiva: $a-a=0$ é divisível por 3 para todo $a$.
2. Simétrica: se $a-b=3k$, então $b-a=3(-k)$, ainda divisível por 3.
3. Transitiva: $a-b=3k$ e $b-c=3\ell$ dão $a-c=3(k+\ell)$.

Assim, a congruência módulo 3 é uma relação de equivalência com classes $[0],[1],[2]$, e módulo $n$ particiona $\mathbb Z$ em $n$ classes de restos em geral.

## Contando partições com os números de Bell

Elementos equivalentes se agrupam em blocos: cada bloco é uma classe, os blocos nunca se sobrepõem e todo elemento está em exatamente um. Em $\{1,2,3\}$ as partições são $\{123\}$, três do tipo $\{12|3\}$ e $\{1|2|3\}$: 5 no total. Assim, o número de relações de equivalência em um conjunto de 3 elementos é o número de Bell $B_3=5$, e $B_n$ os conta para $n$ em geral.

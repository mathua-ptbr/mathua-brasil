# Submódulos e Módulos Quocientes

**Submódulo:** Seja $M$ um módulo sobre um anel $R$. Um subconjunto $N \subseteq M$ é um submódulo se for um subgrupo aditivo de $M$ e for fechado sob multiplicação por escalar: $n \in N$ e $r \in R$ implicam $rn \in N$.

## Fechado sob adição e multiplicação por escalar

As duas condições de fechamento espelham o que um subgrupo precisa de um grupo, e acrescentam a ação do anel. Um submódulo contém 0, porque um subgrupo aditivo contém, e é fechado sob negação. Quando $R$ é um corpo, os módulos são espaços vetoriais e os submódulos são exatamente os subespaços; quando $R$ é $Z$, os módulos são grupos abelianos e os submódulos são exatamente os subgrupos.

## Resolvido: submódulos de Z_6

Os submódulos do $Z$-módulo $Z_6$ são os seus subgrupos.

1. $\{0\}$ e o próprio $Z_6$.
2. O subgrupo de ordem 2, a saber, $\{0, 3\}$.
3. O subgrupo de ordem 3, a saber, $\{0, 2, 4\}$.

Cada um é fechado sob adição módulo 6 e sob multiplicação por qualquer número inteiro, logo cada um é um submódulo.

## Quocientes de módulos

Dado um submódulo $N$, o quociente $M/N$ é o conjunto das classes laterais $m + N$ com adição e multiplicação por escalar definidas sobre representantes. A boa definição usa o fato de que $N$ é um submódulo, e não meramente um subconjunto. O quociente é novamente um $R$-módulo, e a aplicação $m \mapsto m + N$ é um homomorfismo de módulos cujo núcleo é exatamente $N$.

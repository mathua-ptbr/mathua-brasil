# Ideais primos e maximais

Ao longo desta aula, $R$ é um anel comutativo com identidade. Essa convenção importa, porque as equivalências abaixo leem o quociente $R/I$, e é o contexto comutativo que faz de $R/I$ um anel cuja aritmética reflete a divisibilidade em $R$.

## Quocientes que são domínios ou corpos

Um ideal $P$ é primo quando $R/P$ é um domínio de integridade, e um ideal $M$ é maximal quando $R/M$ é um corpo. A multiplicação no quociente é $(a + P)(b + P) = ab + P$, então $ab \in P$ exatamente quando o produto das duas classes é zero. Portanto, $P$ é primo exatamente quando $ab \in P$ implica $a \in P$ ou $b \in P$.

## Resolvido: ideais primos e maximais de Z

1. $Z/(n)$ é isomorfo a $Z_n$, que é um domínio de integridade exatamente quando $n$ é primo.
2. Assim, os ideais primos de $Z$ são $(0)$ juntamente com $(p)$ para cada primo $p$.
3. Todo ideal primo não nulo $(p)$ é maximal, porque $Z_p$ é um corpo; o ideal $(0)$ é primo porque $Z$ é um domínio, mas não é maximal porque $Z$ não é um corpo.

## Primo nem sempre significa maximal

Um ideal maximal é sempre primo, já que um corpo é um domínio de integridade. A recíproca falha. Em $Z[x]$, o ideal $(0)$ é primo, mas não é maximal, e $(x)$ é primo porque $Z[x]/(x)$ é isomorfo a $Z$, que é um domínio, mas não um corpo. As duas noções são mantidas distintas justamente porque a contenção pode continuar além de um ideal primo.

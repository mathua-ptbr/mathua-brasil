# Axiomas de Probabilidade

**Axiomas de Kolmogorov:** Uma probabilidade em um espaço amostral $\Omega$ é uma função $P$ sobre os eventos de $\Omega$ com três propriedades: $P(A) \ge 0$ para todo evento, $P(\Omega) = 1$, e $P(\bigcup A_i) = \sum P(A_i)$ para qualquer família enumerável de eventos dois a dois disjuntos.

## Os três axiomas

A não negatividade diz que nenhum evento tem probabilidade negativa. A normalização fixa o espaço amostral inteiro com probabilidade um. A aditividade enumerável faz com que uniões disjuntas se somem, e é o axioma que separa uma medida genuína de uma função de conjunto meramente finitamente aditiva. Todas as outras regras da probabilidade são consequência desses três, e é por isso que os axiomas podem ser enunciados de forma tão breve.

## Resolvido: a regra do complemento

Os eventos $A$ e seu complemento são disjuntos e sua união é $\Omega$. A aditividade enumerável aplicada a essa família de dois eventos dá $P(A) + P(\text{não } A) = P(\Omega)$, e a normalização transforma o lado direito em um. Reorganizando, obtém-se $P(\text{não } A) = 1 - P(A)$. O mesmo argumento com o evento vazio mostra que $P(\emptyset)$ é zero, porque $\Omega$ e o conjunto vazio particionam $\Omega$.

## Consequências e independência

A monotonicidade, a identidade da inclusão-exclusão e a cota da união decorrem todas dos axiomas. A independência não: ela é uma suposição de modelagem adicional, a equação $P(A \cap B) = P(A)P(B)$ imposta sobre a medida. Manter as duas ideias separadas é importante porque uma probabilidade pode satisfazer os axiomas e ainda assim falhar em toda afirmação de independência que um modelo descuidado faz.

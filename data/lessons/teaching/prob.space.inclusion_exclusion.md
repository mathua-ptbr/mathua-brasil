# Inclusão-Exclusão

**Inclusão-exclusão:** Para dois eventos, $P(A \cup B) = P(A) + P(B) - P(A \cap B)$.

## Contando a interseção duas vezes

Somar $P(A)$ e $P(B)$ conta os resultados em ambos os eventos duas vezes. Subtrair a probabilidade da interseção remove a cópia extra e deixa exatamente a probabilidade da união. Esta é a forma probabilística da identidade de contagem $|A \cup B| = |A| + |B| - |A \cap B|$, e com resultados igualmente prováveis as duas são a mesma afirmação.

## Resolvido: dois eventos

Suponha que um espaço amostral tenha cem resultados igualmente prováveis, o evento $A$ tenha quarenta deles, o evento $B$ tenha trinta, e a interseção deles tenha dez. A união então tem $40 + 30 - 10 = 60$ resultados, logo $P(A \cup B) = 60/100 = 0,6$. Conferir com o complemento é um hábito útil: a união deixa de fora $100 - 60 = 40$ resultados, que é o complemento de $A \cup B$.

## Três eventos e além

Para três eventos a identidade é $P(A \cup B \cup C) = \sum P(\text{individuais}) - \sum P(\text{pares}) + P(A \cap B \cap C)$, com os sinais alternando. Em geral, uma união de $n$ eventos é a soma alternada sobre todas as subcoleções não vazias. A mesma identidade fornece a cota da união: descartar os termos negativos deixa $P(\bigcup A_i) \le \sum P(A_i)$.

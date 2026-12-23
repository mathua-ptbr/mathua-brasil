# Equivalência Lógica, De Morgan e Formas Normais

**Equivalência lógica:** $P\equiv Q$ significa que $P$ e $Q$ concordam em todas as linhas de sua tabela-verdade conjunta. As leis de De Morgan, $\lnot(p\land q)\equiv\lnot p\lor\lnot q$ e $\lnot(p\lor q)\equiv\lnot p\land\lnot q$, empurram as negações para os literais. A implicação e a bicondicional se reduzem da mesma forma: $p\to q\equiv\lnot p\lor q$ e $p\leftrightarrow q\equiv(p\to q)\land(q\to p)$.

## Resolvido: De Morgan para o E

Compare os dois lados linha por linha sobre $p,q$:
1. $\lnot(p\land q)$ é falsa em exatamente uma linha: $p$ verdadeira e $q$ verdadeira.
2. $\lnot p\lor\lnot q$ é falsa exatamente quando ambos os disjuntos falham, ou seja, $p$ verdadeira e $q$ verdadeira, a mesma linha.
3. Verdadeira nas outras três linhas em cada caso, então ambas as colunas coincidem em todos os lugares.

Assim, negar uma conjunção a transforma em uma disjunção de negações, e dualmente para as disjunções.

## Resolvido: implicação na FNC

Verifique onde cada lado é falso:
1. $p\to q$ é falsa em exatamente uma linha: $p$ verdadeira, $q$ falsa.
2. $\lnot p\lor q$ falha exatamente quando $\lnot p$ e $q$ falham ambos: $p$ verdadeira, $q$ falsa, a mesma linha.
3. $\lnot p\lor q$ é uma disjunção de literais, portanto já é uma cláusula da FNC.

Logo, $p\to q\equiv\lnot p\lor q$ é a FNC da implicação.

## Resolvido: bicondicional como FND

Encontre as linhas em que a bicondicional é verdadeira:
1. $p\leftrightarrow q$ é verdadeira em duas linhas: ambas verdadeiras, e ambas falsas.
2. Essas linhas dão os mintermos $(p\land q)$ e $(\lnot p\land\lnot q)$, então $p\leftrightarrow q\equiv(p\land q)\lor(\lnot p\land\lnot q)$.
3. Agrupando de outra forma, a mesma tabela é $(p\to q)\land(q\to p)$: cada implicação elimina uma linha falsa.

Assim, a bicondicional é tanto uma conjunção de implicações quanto uma disjunção de mintermos de concordância.

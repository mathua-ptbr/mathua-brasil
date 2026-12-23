# Prova por Contradição

**Contradição:** Para provar $P$, assuma $\lnot P$ e deduza algo falso, $Q\land\lnot Q$; então $\lnot P$ é impossível, logo $P$ vale. Isso difere da contrapositiva, que prova $\lnot Q\to\lnot P$ diretamente sem deduzir nada falso.

## Resolvido: sqrt(2) é irracional

Assuma $\sqrt2=p/q$ com $p,q$ inteiros positivos na forma irredutível:
1. Elevando ao quadrado, obtém-se $2q^2=p^2$, então $p^2$ é par e, portanto, $p$ é par, digamos $p=2r$.
2. Então $2q^2=4r^2$, logo $q^2=2r^2$ e $q$ também é par.
3. Tanto $p$ quanto $q$ serem pares contradiz a forma irredutível, então a suposição é falsa.

Assim, $\sqrt2$ não pode ser escrito como uma fração: é irracional.

## Resolvido: infinitos primos

Assuma que existem apenas finitos primos, $p_1,\dots,p_k$:
1. Forme $N=p_1\cdots p_k+1$, um a mais que o produto deles.
2. $N>1$ tem algum divisor primo $p$, e $p$ não pode ser nenhum $p_i$, pois $N$ deixa resto 1 na divisão por cada $p_i$.
3. Esse $p$ é um primo fora da lista, contradizendo a completude.

Assim, nenhuma lista finita contém todos os primos: existem infinitos.

## Contradição versus contrapositiva

Para mostrar $P\to Q$ por contrapositiva, assuma $\lnot Q$ e deduza $\lnot P$: cada passo é uma implicação verdadeira, nada falso é deduzido. Por contradição, assuma $P\land\lnot Q$ e force $Q\land\lnot Q$. Em geral, recorra à contradição quando $\lnot P$ lhe entrega uma equação ou objeto concreto para forçar até que se rompa.

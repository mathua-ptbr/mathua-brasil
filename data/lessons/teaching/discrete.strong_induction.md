# Indução forte e boa ordenação

**Indução forte:** Para provar $P(n)$ para todo $n\ge0$, mostre $P(0)$ e mostre que $P(k)$ para todo $k<n$ implica $P(n)$. A hipótese cobre todos os casos menores, não apenas o antecessor. É equivalente à indução comum e à boa ordenação: todo subconjunto não vazio de $\mathbb N$ tem um menor elemento.

## Resolvido: todo n > 1 se fatora em primos

Prove $P(n)$: "$n$ é um produto de primos", usando todos os casos menores:
1. Base $P(2)$: 2 é primo, logo é um produto (de um único fator).
2. Fixe $n>2$ e suponha $P(k)$ para todo $2\le k<n$; se $n$ é primo, pronto.
3. Caso contrário, $n=ab$ com $1<a,b<n$, e ambos se fatoram pela hipótese, então concatene as fatorações deles para obter a de $n$.

Assim $P(n)$ vale para todo $n$: fatorar $n$ exige fatores estritamente menores que $n$, exatamente o que a hipótese forte fornece.

## Resolvido: o crescimento de Fibonacci precisa de dois anteriores

Prove $a_n<2^n$ para a sequência de Fibonacci $a_1=a_2=1$, $a_n=a_{n-1}+a_{n-2}$:
1. Bases $P(1)$ e $P(2)$: $1<2$ e $1<4$ valem ambas.
2. Fixe $n>2$ e suponha $P(k)$ para todo $k<n$; em particular $a_{n-1}<2^{n-1}$ e $a_{n-2}<2^{n-2}$.
3. Some: $a_n<2^{n-1}+2^{n-2}<2^{n-1}+2^{n-1}=2^n$.

Assim, recorrências de profundidade 2 exigem a forma forte: o único $P(n-1)$ da indução comum nunca menciona $a_{n-2}$.

## Contraexemplos mínimos

A boa ordenação prova o passo forte por contradição: se algum $P(n)$ falhasse, o conjunto dos que falham teria um menor elemento $m$, e a minimalidade torna $P(k)$ verdadeiro para todo $k<m$. O passo de indução então prova $P(m)$, contradizendo a escolha de $m$. Em geral, argumentos de menor elemento, indução forte e indução comum são três faces do mesmo princípio em $\mathbb N$.

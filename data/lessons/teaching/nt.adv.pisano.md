# Períodos de Pisano

**Período de Pisano:** A sequência de Fibonacci reduzida módulo $n$ é periódica e, como o par $(F_k, F_{k+1})$ determina o restante, ela é periódica desde o início. O período de Pisano $\pi(n)$ é o menor $k > 0$ tal que $F_k \equiv 0$ e $F_{k+1} \equiv 1 \pmod n$.

## Fibonacci módulo n

O par de valores consecutivos é o estado. Há apenas $n^2$ pares possíveis, então a sequência deve se repetir; o par $(0,1)$ é o início, então o primeiro retorno a ele fecha o período. A visão por estados também explica por que o período é finito e por que ele pode ser encontrado por iteração.

## Resolvido: períodos módulo 2, 5 e 6

1. Módulo 2, os pares são $(0,1)$, $(1,1)$, $(1,0)$, $(0,1)$, logo $\pi(2) = 3$.
2. Módulo 5, o par retorna após 20 passos, logo $\pi(5) = 20$.
3. Módulo 6, o período é o mínimo múltiplo comum dos períodos módulo 2 e 3, que é 24.

## Por que o período existe

A recorrência de Fibonacci é determinística sobre o conjunto finito de pares módulo $n$, então toda órbita é eventualmente periódica. Como a transição $(a,b) \mapsto (b,a+b)$ tem determinante $-1$, que é uma unidade módulo $n$, ela é invertível, então a órbita é puramente periódica. O período divide $n^2$ e, na prática, é bem menor.

# Postulado de Bertrand

**Postulado de Bertrand:** Para todo inteiro $n > 1$ existe pelo menos um primo $p$ com $n < p < 2n$. De forma equivalente, a função de contagem de primos satisfaz $\pi(2n) > \pi(n)$ para todo $n > 1$.

## Um primo em cada intervalo (n, 2n)

O enunciado é uma garantia de densidade: por mais longe que se vá, o intervalo de $n$ até o dobro de $n$ nunca fica vazio de primos. É mais fraco que o teorema dos números primos, que diz que a contagem cresce como $n/\log n$, mas é elementar o suficiente para ser provado sem análise complexa.

## Resolvido: verificando n = 100

1. Aplique o postulado com $n = 100$: algum primo está estritamente entre 100 e 200.
2. De fato, 101 é primo, e há muitos outros no intervalo.
3. Para $n = 2$, o intervalo é $(2,4)$ e 3 é o primo garantido.

## De Bertrand ao teorema dos números primos

Chebyshev provou o postulado em 1850, e Erdős deu uma prova elementar em 1932. O teorema dos números primos o implica para $n$ grande, porque a contagem até $2n$ acaba superando a contagem até $n$ por uma margem ampla. O postulado de Bertrand é o primeiro passo clássico desde a infinitude dos primos de Euclides em direção a uma distribuição quantitativa.

# O Símbolo de Jacobi

**Símbolo de Jacobi:** Para um $n$ ímpar positivo com fatoração em primos $n = p_1^{e_1}\cdots p_k^{e_k}$, o símbolo de Jacobi é $(a/n) = (a/p_1)^{e_1}\cdots(a/p_k)^{e_k}$, o produto dos símbolos de Legendre. Ele é definido para $n$ ímpar composto, o que o símbolo de Legendre não é.

## Estendendo Legendre para módulos compostos

O símbolo de Jacobi herda a multiplicatividade em ambos os argumentos e a lei de reciprocidade, de modo que pode ser calculado fatorando $n$ ou pelo algoritmo de reciprocidade sem fatorar. Seu valor é $\pm 1$ quando $\gcd(a,n)=1$ e 0 caso contrário.

## Resolvido: duas fatorações

1. $(2/15) = (2/3)(2/5) = (-1)(-1) = 1$.
2. $(7/15) = (7/3)(7/5) = (1/3)(2/5) = 1 \cdot (-1) = -1$.
3. $(6/35) = (2/35)(3/35) = (-1)(1) = -1$.

## O que Jacobi diz e o que não diz

$(a/n) = -1$ prova que $a$ não é um quadrado módulo $n$. Mas $(a/n) = 1$ não prova que $a$ é um quadrado quando $n$ é composto: o símbolo é um produto de símbolos de Legendre, e um número par de falhas pode se cancelar. Essa lacuna é a razão pela qual o símbolo de Jacobi sozinho não consegue decidir a quadraticidade de resíduos para $n$ composto.

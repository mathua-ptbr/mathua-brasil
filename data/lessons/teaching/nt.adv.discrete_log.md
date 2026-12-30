# Logaritmos discretos

**Logaritmo discreto:** No grupo multiplicativo módulo um primo $p$, fixe uma raiz primitiva $g$. Todo resíduo não nulo $h$ é $g^x$ para um único $x$ em $1,\dots,p-1$, e esse expoente é o logaritmo discreto $\log_g h$.

## O inverso da exponenciação

A exponenciação é fácil: a exponenciação por quadrados sucessivos calcula $g^x \bmod p$ em tempo polinomial em $\log x$. O problema inverso, recuperar $x$ a partir de $g$ e $h$, acredita-se ser difícil em geral, e essa assimetria é a base da troca de chaves de Diffie-Hellman e da segurança dos criptossistemas de logaritmo discreto.

## Resolvido: um logaritmo módulo 11

1. Tome $p = 11$ e a raiz primitiva $g = 2$.
2. As potências são 2, 4, 8, 5, 10, 9, 7, 3, 6, 1 para os expoentes de 1 a 10.
3. Como $2^6 = 9$, o logaritmo discreto de 9 na base 2 é 6.

## Dificuldade e criptografia

O ataque ingênuo lista todas as $p-1$ potências, o que é exponencial no número de dígitos. Algoritmos mais rápidos, como o passo de bebê e passo de gigante e o cálculo de índices, melhoram o limite, mas continuam impraticáveis para primos grandes. Escolher um primo com um fator primo grande em $p-1$ bloqueia a redução de Pohlig-Hellman a subgrupos pequenos.

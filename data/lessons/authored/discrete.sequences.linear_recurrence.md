# Resolvendo recorrências lineares

Uma **recorrência linear homogênea** expressa cada termo como uma combinação linear fixa de termos anteriores, como \(a_n = 5a_{n-1} - 6a_{n-2}\). Suas soluções são construídas a partir das raízes de um polinômio, e as condições iniciais determinam os coeficientes.

## A equação característica

Substituindo o palpite \(a_n = r^n\), obtém-se \(r^n = 5r^{n-1} - 6r^{n-2}\), e dividindo por \(r^{n-2}\) chega-se à **equação característica** \(r^2 - 5r + 6 = 0\). Suas raízes são 2 e 3, então tanto \(2^n\) quanto \(3^n\) satisfazem a recorrência.

Como a recorrência é linear e homogênea, qualquer combinação \(A \cdot 2^n + B \cdot 3^n\) também a satisfaz. Essa é a solução geral quando as raízes são distintas; uma raiz repetida introduz um fator \(n\).

## Condições iniciais

Os coeficientes vêm dos dois primeiros termos. Com \(a_0 = 2\) e \(a_1 = 5\), as equações são \(A + B = 2\) e \(2A + 3B = 5\). Subtraindo o dobro da primeira da segunda, obtém-se \(B = 1\), logo \(A = 1\), e \(a_n = 2^n + 3^n\).

A verificação é uma substituição, e não um rearranjo: \(a_0 = 1 + 1 = 2\), \(a_1 = 2 + 3 = 5\), e \(5a_{n-1} - 6a_{n-2} = 5(2^{n-1} + 3^{n-1}) - 6(2^{n-2} + 3^{n-2})\), que se simplifica para \(2^n + 3^n\).

## Verificando a forma fechada

Uma forma fechada pode ser escrita de mais de uma maneira, e expressões equivalentes são igualmente corretas: \(3^n + 2^n\) é a mesma função que \(2^n + 3^n\). O que não é equivalente é uma combinação errada, como \(2 \cdot 3^n\), que satisfaz a recorrência, mas não as condições iniciais.

A solução geral sempre tem tantos coeficientes livres quanto a ordem da recorrência, e são as condições iniciais que os determinam. Uma fórmula com as raízes certas e os coeficientes errados é o erro mais comum, e substituir \(n = 0\) e \(n = 1\) o detecta.

# Lacunas entre primos e o próximo primo

**Lacuna entre primos:** A diferença entre dois primos consecutivos. A lacuna após um primo $p$ é $q - p$, em que $q$ é o próximo primo. Encontrar o próximo primo significa testar $p+1, p+2, \dots$ até que apareça um primo.

## A distância entre primos consecutivos

A lacuna de 2 a 3 é 1, e toda lacuna posterior é par, pois todo primo maior que 2 é ímpar. A lacuna pode ser arbitrariamente grande: os $n-1$ números consecutivos $n!+2, \dots, n!+n$ são todos compostos. As lacunas médias crescem como $\log p$ pelo teorema dos números primos, mas as lacunas individuais oscilam.

## Resolvido: lacunas em torno de 23 e 89

1. Após 23, os candidatos de 24 a 28 são compostos e 29 é primo, então a lacuna é 6.
2. Após 89, o próximo primo é 97, então a lacuna é 8.
3. O menor primo acima de 100 é 101; acima de 200 é 211.

## Lacunas grandes e o teorema dos números primos

O teorema dos números primos diz que a quantidade de primos até $x$ é assintótica a $x/\log x$, então a lacuna média perto de $x$ é aproximadamente $\log x$. Ele não controla lacunas individuais, e as maiores lacunas conhecidas são encontradas buscando padrões com restrições. Lacunas limitadas entre primos, por outro lado, são objeto de avanços recentes.

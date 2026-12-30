# Raízes Quadradas Módulo um Primo

**Raiz quadrada modular:** Para um primo ímpar $p$ e um resíduo quadrático $a$, a congruência $x^2 \equiv a \pmod p$ tem exatamente duas soluções, $x$ e $p-x$. A menor delas está em $1,\dots,(p-1)/2$.

## Duas raízes quando uma existe

O polinômio $x^2-a$ tem no máximo duas raízes sobre um corpo, e se $x$ é uma delas, então $-x = p-x$ é a outra. Quando $a$ é um não resíduo, não há raiz alguma, o que o critério de Euler detecta calculando $a^{(p-1)/2} \bmod p$: o valor é 1 para um resíduo e $-1$ para um não resíduo.

## Resolvido: raízes módulo 11 e 13

1. Módulo 11, $4^2 = 16 \equiv 5$ e $7^2 = 49 \equiv 5$, então as raízes de 5 são 4 e 7.
2. Módulo 13, $4^2 = 16 \equiv 3$ e $9^2 = 81 \equiv 3$, então as raízes de 3 são 4 e 9.
3. A menor raiz é a que está abaixo de $p/2$, aqui 4 em ambos os casos.

## Encontrando uma raiz na prática

Para $p$ pequeno, procure entre os resíduos. Para $p$ grande com $p \equiv 3 \pmod 4$, a raiz é $a^{(p+1)/4}$; para $p \equiv 1 \pmod 4$, o algoritmo de Tonelli-Shanks trata o caso geral. Ambos executam em tempo polinomial uma vez que um não resíduo quadrático esteja disponível.

# Soluções em séries de potências

**Solução em série de potências:** Suponha $y = \sum a_n x^n$ (ou uma série em torno de outro ponto), substitua na EDO e iguale os coeficientes de cada potência. O resultado é uma recorrência para os $a_n$, que determina a solução a partir de seus valores iniciais.

## Coeficientes a partir da recorrência

Derivar a série desloca o índice, de modo que cada termo da EDO se torna uma série. Igualar o coeficiente de $x^n$ a zero para todo $n$ fornece a recorrência. Para uma equação de primeira ordem a recorrência é um passo; para uma equação de segunda ordem ela liga $a_{n+2}$ aos coeficientes anteriores.

## Resolvido: exponencial e cosseno

1. Para $y' = 2y$ com $y(0) = 1$, a solução é $e^{2x} = \sum (2x)^n/n!$, logo $a_2 = 4/2 = 2$.
2. Para $y'' + y = 0$ com $y(0)=1$ e $y'(0)=0$, a solução é $\cos x = 1 - x^2/2 + \cdots$, logo $a_2 = -1/2$.
3. Para $y'' - y = 0$ com os mesmos dados, a solução é $\cosh x = 1 + x^2/2 + \cdots$, logo $a_2 = 1/2$.

## Raio e pontos singulares

Uma série de potências resolve a equação em um intervalo onde o coeficiente de $y''$ não se anula e os demais coeficientes são analíticos; um ponto onde o coeficiente líder se anula é singular. Em um ponto singular regular, o método de Frobenius permite uma série com potência fracionária ou deslocada. O raio de convergência é limitado pelo ponto singular mais próximo no plano complexo.

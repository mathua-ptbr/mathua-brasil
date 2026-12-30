# Equações de Cauchy-Euler

**Equação de Cauchy-Euler:** Uma equação linear da forma $x^2 y'' + a x y' + b y = 0$ com coeficientes constantes nas derivadas de potências decrescentes de $x$. A substituição $y = x^m$ a transforma na equação algébrica $m(m-1) + a m + b = 0$.

## Potências de x como soluções

Cada derivada de $x^m$ diminui a potência em uma unidade e multiplica pelo expoente anterior, de modo que $x^2 y''$ e $x y'$ retornam ambos como múltiplos de $x^m$. As potências se cancelam, restando uma equação quadrática em $m$.

## Resolvido: três casos característicos

1. $x^2 y'' - 2x y' + 2y = 0$ fornece $m^2 - 3m + 2 = 0$, raízes 1 e 2, logo $y = C_1 x + C_2 x^2$.
2. $x^2 y'' - 3x y' + 4y = 0$ fornece $m^2 - 4m + 4 = 0$, uma raiz dupla em 2, logo $y = (C_1 + C_2 \ln x)x^2$.
3. $x^2 y'' + x y' + y = 0$ fornece $m^2 + 1 = 0$, raízes complexas $\pm i$, logo $y = C_1\cos(\ln x) + C_2\sin(\ln x)$.

## Por que a substituição funciona

A equação é invariante sob a mudança de escala $x \mapsto cx$, e é por isso que as funções potência são as soluções naturais. Os três casos de raízes espelham a equação de coeficientes constantes, com $\ln x$ substituindo $x$ nos casos de raiz repetida e oscilatório. A equação é singular em $x = 0$, de modo que as soluções vivem em um intervalo que evita a origem.

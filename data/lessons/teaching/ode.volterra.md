# Equações Integrais de Volterra

**Volterra de segunda espécie:** $y(x) = f(x) + \int_0^x K(x,t) y(t) dt$ com núcleo contínuo $K$, o limite superior se move com $x$, então o passado se acumula. $K$ e $f$ contínuos garantem exatamente uma solução contínua.

## Resolvido: derivando de volta para uma EDO

Resolva $y(x) = 1 + \int_0^x 2y(t) dt$:
1. Derive: $y' = 2y$ (o limite superior da integral fornece o integrando em $x$).
2. Leia o valor inicial da equação em $x = 0$: $y(0) = 1$.
3. Resolva $y' = 2y$, $y(0) = 1$: $y = e^{2x}$, logo $y(1) = e^2$.

Assim, equações de Volterra sem convolução com núcleos constantes são EDOs disfarçadas.

## Resolvido: as iteradas de Picard convergem

Construa $y(x) = 1 + \int_0^x y(t) dt$ por iteração a partir de $y_0 = 1$:
1. $y_1 = 1 + \int_0^x 1 \, dt = 1 + x$.
2. $y_2 = 1 + \int_0^x (1 + t) dt = 1 + x + x^2/2$.
3. O padrão é a série exponencial: $y_n \to e^x$.

Assim, a iteração de Picard converge para a solução única, o mesmo $e^x$ que a derivação fornece.

## Resolvente e caminhos via Laplace

Núcleos repetidos somam-se à resolvente $R$ com $y = f + \int R f$ (uma série de Neumann que sempre converge para Volterra), e núcleos de convolução $K(x - t)$ se entregam às transformadas de Laplace. Derive quando o núcleo for simples; itere ou transforme caso contrário.

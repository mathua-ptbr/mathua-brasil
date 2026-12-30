# Equações Diferenciais Lineares de Primeira Ordem

Uma EDO linear de primeira ordem tem a forma padrão:

$$\frac{dy}{dx} + P(x)y = Q(x)$$

## Método do Fator Integrante

1. Encontre o fator integrante: $\mu(x) = e^{\int P(x) dx}$
2. Multiplique ambos os lados por $\mu(x)$:
   $$\mu(x)\frac{dy}{dx} + \mu(x)P(x)y = \mu(x)Q(x)$$
   O lado esquerdo se torna $\frac{d}{dx}[\mu(x)y]$.
3. Integre:
   $$\mu(x)y = \int \mu(x)Q(x) dx + C$$
4. Resolva para $y$.

**Exemplo 1:** Resolva $\frac{dy}{dx} + 2y = 6e^{x}$.

$P(x) = 2$, então $\mu = e^{\int 2 dx} = e^{2x}$.
Multiplique: $e^{2x}\frac{dy}{dx} + 2e^{2x}y = 6e^{3x}$
O lado esquerdo é $\frac{d}{dx}[e^{2x}y] = 6e^{3x}$.
Integre: $e^{2x}y = \int 6e^{3x} dx = 2e^{3x} + C$
$$y = 2e^{x} + Ce^{-2x}$$

**Exemplo 2:** Resolva $\frac{dy}{dx} + \frac{1}{x}y = x^2$, $x > 0$.

$P(x) = \frac{1}{x}$, então $\mu = e^{\int \frac{1}{x} dx} = e^{\ln x} = x$.
Multiplique: $x\frac{dy}{dx} + y = x^3$
O lado esquerdo é $\frac{d}{dx}[xy] = x^3$.
Integre: $xy = \int x^3 dx = \frac{x^4}{4} + C$
$$y = \frac{x^3}{4} + \frac{C}{x}$$

**Exemplo 3:** Resolva o PVI $\frac{dy}{dx} + 3y = \sin x$, $y(0) = 1$.

$\mu = e^{3x}$.
$\frac{d}{dx}[e^{3x}y] = e^{3x}\sin x$
$e^{3x}y = \int e^{3x}\sin x dx = \frac{e^{3x}}{10}(3\sin x - \cos x) + C$
$$y = \frac{1}{10}(3\sin x - \cos x) + Ce^{-3x}$$
Usando $y(0) = 1$: $1 = \frac{1}{10}(-1) + C$, então $C = \frac{11}{10}$.
$$y = \frac{1}{10}(3\sin x - \cos x) + \frac{11}{10}e^{-3x}$$

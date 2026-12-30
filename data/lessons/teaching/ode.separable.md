# Equações Diferenciais Separáveis

Uma equação diferencial de primeira ordem é **separável** se puder ser escrita como:

$$\frac{dy}{dx} = f(x)g(y)$$

em que o lado direito se fatora em um produto de uma função de $x$ por uma função de $y$.

## Método de Resolução

1. Separe as variáveis: $\frac{1}{g(y)} dy = f(x) dx$
2. Integre ambos os lados: $\int \frac{1}{g(y)} dy = \int f(x) dx$
3. Resolva para $y$, se possível.

**Exemplo 1:** Resolva $\frac{dy}{dx} = 2xy$.

Separe: $\frac{1}{y} dy = 2x dx$
Integre: $\int \frac{1}{y} dy = \int 2x dx$
$$\ln|y| = x^2 + C$$
$$y = \pm e^{x^2 + C} = Ae^{x^2}$$ em que $A = \pm e^C$.

**Exemplo 2:** Resolva o problema de valor inicial $\frac{dy}{dx} = y^2$, $y(0) = 1$.

Separe: $\frac{1}{y^2} dy = dx$
Integre: $\int y^{-2} dy = \int dx$
$$-y^{-1} = x + C$$
$$y = -\frac{1}{x + C}$$
Use $y(0) = 1$: $1 = -\frac{1}{C}$, logo $C = -1$.
$$y = -\frac{1}{x - 1} = \frac{1}{1 - x}$$

**Exemplo 3:** Resolva $\frac{dy}{dx} = 3x^2 e^{-y}$.

Separe: $e^y dy = 3x^2 dx$
Integre: $e^y = x^3 + C$
$$y = \ln(x^3 + C)$$

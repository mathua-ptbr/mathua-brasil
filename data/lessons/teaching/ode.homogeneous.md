# Equações Diferenciais Homogêneas

Uma EDO de primeira ordem é **homogênea** se puder ser escrita como:

$$\frac{dy}{dx} = F\left(\frac{y}{x}\right)$$

## Método de Substituição

Use a substituição $v = \frac{y}{x}$, de modo que $y = vx$ e $\frac{dy}{dx} = v + x\frac{dv}{dx}$.

A equação se torna:
$$v + x\frac{dv}{dx} = F(v)$$
$$x\frac{dv}{dx} = F(v) - v$$

Esta é separável em $v$ e $x$.

**Exemplo 1:** Resolva $\frac{dy}{dx} = \frac{x^2 + y^2}{xy}$.

Reescreva: $\frac{dy}{dx} = \frac{x}{y} + \frac{y}{x} = \frac{1}{v} + v$ onde $v = y/x$.

Substitua $y = vx$:
$v + x\frac{dv}{dx} = \frac{1}{v} + v$
$x\frac{dv}{dx} = \frac{1}{v}$
$v dv = \frac{1}{x} dx$

Integre: $\frac{v^2}{2} = \ln|x| + C$
$v^2 = 2\ln|x| + C$
$\frac{y^2}{x^2} = \ln(x^2) + C$
$$y^2 = x^2\ln(Cx^2)$$

**Exemplo 2:** Resolva $\frac{dy}{dx} = \frac{y + \sqrt{x^2 + y^2}}{x}$.

Divida o numerador e o denominador por $x$:
$\frac{dy}{dx} = \frac{y}{x} + \sqrt{1 + (\frac{y}{x})^2} = v + \sqrt{1 + v^2}$

Substitua $y = vx$:
$v + x\frac{dv}{dx} = v + \sqrt{1 + v^2}$
$x\frac{dv}{dx} = \sqrt{1 + v^2}$
$\frac{dv}{\sqrt{1 + v^2}} = \frac{dx}{x}$

Integre: $\sinh^{-1}(v) = \ln|x| + C$
$v = \sinh(\ln|x| + C)$
$$y = x \sinh(\ln|x| + C)$$

**Observação:** Uma EDO homogênea é diferente de uma EDO linear homogênea (em que $Q(x) = 0$). O termo "homogênea" tem dois significados diferentes na teoria das EDOs.

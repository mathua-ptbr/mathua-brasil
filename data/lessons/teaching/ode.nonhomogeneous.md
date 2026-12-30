# EDOs Lineares Não Homogêneas

Uma EDO linear não homogênea de segunda ordem tem a forma:

$$y'' + p(x)y' + q(x)y = r(x)$$

onde $r(x) \neq 0$. A **solução geral** é:

$$y = y_h + y_p$$

onde $y_h$ resolve a equação homogênea ($y'' + py' + qy = 0$) e $y_p$ é qualquer solução particular.

## Método dos Coeficientes a Determinar

Para equações de coeficientes constantes com $r(x)$ de forma especial:

**Caso 1:** $r(x) = e^{\alpha x}$, Tente $y_p = Ae^{\alpha x}$.
**Caso 2:** $r(x) = \cos(\beta x)$ ou $\sin(\beta x)$, Tente $y_p = A\cos(\beta x) + B\sin(\beta x)$.
**Caso 3:** $r(x) = polinômio$, Tente $y_p$ como um polinômio geral de mesmo grau.

**Regra de modificação:** Se a forma tentativa já for solução da equação homogênea, multiplique por $x$ (ou $x^2$ se necessário).

**Exemplo 1:** Resolva $y'' - 3y' + 2y = e^{3x}$.

Homogênea: $r^2 - 3r + 2 = 0$, raízes $r = 1, 2$.
$y_h = C_1e^x + C_2e^{2x}$

Particular: Tente $y_p = Ae^{3x}$, substitua:
$9Ae^{3x} - 9Ae^{3x} + 2Ae^{3x} = 2Ae^{3x} = e^{3x}$, então $A = 1/2$.

Solução geral: $y = C_1e^x + C_2e^{2x} + \frac{1}{2}e^{3x}$

**Exemplo 2:** Resolva $y'' + y = \sin x$.

Homogênea: $r^2 + 1 = 0$, raízes $r = \pm i$.
$y_h = C_1\cos x + C_2\sin x$

Particular: Como $\sin x$ já está em $y_h$, tente $y_p = Ax\cos x + Bx\sin x$.
Após a substituição: $A = 0$, $B = -\frac{1}{2}$.
$y_p = -\frac{1}{2}x\cos x$

Solução geral: $y = C_1\cos x + C_2\sin x - \frac{1}{2}x\cos x$

## Variação dos Parâmetros

Para qualquer $r(x)$, dadas duas soluções linearmente independentes $y_1, y_2$ da equação homogênea:

$$y_p = -y_1 \int \frac{y_2 r}{W} dx + y_2 \int \frac{y_1 r}{W} dx$$

onde $W = y_1y_2' - y_2y_1'$ é o wronskiano.

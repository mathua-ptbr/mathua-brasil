# Equações Diferenciais Exatas

Uma equação diferencial $M(x,y) dx + N(x,y) dy = 0$ é **exata** se existe uma função $\psi(x,y)$ tal que:

$$\frac{\partial \psi}{\partial x} = M, \quad \frac{\partial \psi}{\partial y} = N$$

**Condição de exatidão:** A equação é exata se e somente se:

$$\frac{\partial M}{\partial y} = \frac{\partial N}{\partial x}$$

## Método de Resolução

1. Verifique a exatidão: confirme que $\frac{\partial M}{\partial y} = \frac{\partial N}{\partial x}$.
2. Encontre $\psi$ por integração:
   $$\psi = \int M dx + h(y)$$
3. Determine $h(y)$ usando $\frac{\partial \psi}{\partial y} = N$.
4. A solução geral é $\psi(x, y) = C$.

**Exemplo 1:** Resolva $(2xy + 1) dx + (x^2 + 3y^2) dy = 0$.

$M = 2xy + 1$, $N = x^2 + 3y^2$
$\frac{\partial M}{\partial y} = 2x$, $\frac{\partial N}{\partial x} = 2x$ (exata)

$\psi = \int (2xy + 1) dx = x^2y + x + h(y)$
$\frac{\partial \psi}{\partial y} = x^2 + h'(y) = x^2 + 3y^2$, logo $h'(y) = 3y^2$, $h(y) = y^3$.

Solução: $x^2y + x + y^3 = C$

**Exemplo 2:** Resolva $(e^y + \cos x) dx + (xe^y + 2y) dy = 0$.

$M = e^y + \cos x$, $N = xe^y + 2y$
$\frac{\partial M}{\partial y} = e^y$, $\frac{\partial N}{\partial x} = e^y$ (exata)

$\psi = \int (e^y + \cos x) dx = xe^y + \sin x + h(y)$
$\frac{\partial \psi}{\partial y} = xe^y + h'(y) = xe^y + 2y$, logo $h'(y) = 2y$, $h(y) = y^2$.

Solução: $xe^y + \sin x + y^2 = C$

## Fatores Integrantes (de Não Exata para Exata)

Se $\frac{\partial M}{\partial y} \neq \frac{\partial N}{\partial x}$, podemos encontrar um fator integrante $\mu(x)$ ou $\mu(y)$:

- Se $\frac{M_y - N_x}{N}$ depende apenas de $x$: $\mu(x) = e^{\int \frac{M_y - N_x}{N} dx}$
- Se $\frac{N_x - M_y}{M}$ depende apenas de $y$: $\mu(y) = e^{\int \frac{N_x - M_y}{M} dy}$

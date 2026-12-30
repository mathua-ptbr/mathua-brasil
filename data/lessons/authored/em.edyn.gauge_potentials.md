# Potenciais eletrodinâmicos e gauge de Lorenz

Em eletrodinâmica, $\mathbf{E}$ e $\mathbf{B}$ formam seis componentes escalares acopladas regidas por oito equações de Maxwell escalares de primeira ordem. Introduzir o potencial escalar $V(\mathbf{r}, t)$ e o potencial vetorial magnético $\mathbf{A}(\mathbf{r}, t)$ satisfaz automaticamente as duas equações de Maxwell homogêneas ($\nabla\cdot\mathbf{B} = 0$ e $\nabla\times\mathbf{E} = -\partial\mathbf{B}/\partial t$), reduzindo o sistema a quatro componentes. Como os campos físicos são invariantes sob uma transformação de gauge simultânea de $V$ e $\mathbf{A}$, somos livres para impor a condição de **gauge de Lorenz** — que desacopla $V$ e $\mathbf{A}$ completamente em quatro equações de onda não homogêneas idênticas propagando-se à velocidade $c$.

## Campo elétrico eletrodinâmico a partir dos potenciais escalar e vetorial

Como $\nabla\cdot\mathbf{B} = 0$ ainda vale em eletrodinâmica, mantemos $\mathbf{B} = \nabla\times\mathbf{A}$. Substituindo isso na lei de Faraday $\nabla\times(\mathbf{E} + \partial\mathbf{A}/\partial t) = \mathbf{0}$, vemos que $\mathbf{E} + \partial\mathbf{A}/\partial t$ tem rotacional nulo e, portanto, é igual a $-\nabla V$:
$$\mathbf{E}(\mathbf{r}, t) = -\nabla V(\mathbf{r}, t) - \frac{\partial \mathbf{A}(\mathbf{r}, t)}{\partial t}, \qquad \mathbf{B}(\mathbf{r}, t) = \nabla \times \mathbf{A}(\mathbf{r}, t).$$
Tanto os gradientes espaciais de tensão quanto os potenciais vetoriais variáveis no tempo agora contribuem para o campo elétrico físico.

## Transformação de gauge que preserva os campos físicos E e B

Para qualquer função escalar suave $\Lambda(\mathbf{r}, t)$, transformar simultaneamente
$$\mathbf{A}' = \mathbf{A} + \nabla\Lambda, \qquad V' = V - \frac{\partial\Lambda}{\partial t}$$
deixa ambos os campos físicos completamente invariantes: $\mathbf{B}' = \nabla\times\mathbf{A}' = \mathbf{B}$ e $\mathbf{E}' = -\nabla(V - \partial_t\Lambda) - \partial_t(\mathbf{A} + \nabla\Lambda) = -\nabla V - \partial_t\mathbf{A} = \mathbf{E}$. Apenas grandezas invariantes de gauge (como $\mathbf{E}$, $\mathbf{B}$ e fases de circuitos fechados) são diretamente observáveis.

## Condição de gauge de Lorenz ligando derivadas espaciais e temporais

Impor a condição de **gauge de Lorenz**
$$\nabla\cdot\mathbf{A} + \frac{1}{c^2}\frac{\partial V}{\partial t} = 0 \qquad \left(\text{equivalentemente } \nabla\cdot\mathbf{A} + \mu_0\varepsilon_0\frac{\partial V}{\partial t} = 0\right)$$
elimina todo o acoplamento cruzado entre $V$ e $\mathbf{A}$ na lei de Gauss e na lei de Ampère-Maxwell, produzindo duas equações de onda completamente desacopladas:
$$\nabla^2 V - \frac{1}{c^2}\frac{\partial^2 V}{\partial t^2} = -\frac{\rho}{\varepsilon_0}, \qquad \nabla^2 \mathbf{A} - \frac{1}{c^2}\frac{\partial^2 \mathbf{A}}{\partial t^2} = -\mu_0 \mathbf{J}.$$

## Definição

O potencial escalar eletrodinâmico $V(\mathbf{r}, t)$ tem unidade SI volt ($\text{V}$), o potencial vetorial magnético $\mathbf{A}(\mathbf{r}, t)$ tem unidade $\text{V}\cdot\text{s/m} = \text{T}\cdot\text{m}$ e o escalar de gauge $\Lambda(\mathbf{r}, t)$ tem unidade SI weber ($\text{V}\cdot\text{s} = \text{T}\cdot\text{m}^2$, dimensão $\text{M}\cdot\text{L}^2\cdot\text{T}^{-2}\cdot\text{I}^{-1}$). O operador de onda d'Alembertiano é $\Box = \nabla^2 - \frac{1}{c^2}\frac{\partial^2}{\partial t^2}$ (unidades $\text{m}^{-2}$). Observe a grafia: Ludvig **Lorenz** (físico dinamarquês, 1867) formulou a condição de gauge, distinto de Hendrik Lorentz, da lei da força.

## Dedução

Substitua $\mathbf{E} = -\nabla V - \partial\mathbf{A}/\partial t$ e $\mathbf{B} = \nabla\times\mathbf{A}$ nas duas equações de Maxwell não homogêneas:
1. Lei de Gauss: $-\nabla^2 V - \frac{\partial}{\partial t}(\nabla\cdot\mathbf{A}) = \rho/\varepsilon_0$.
2. Lei de Ampère-Maxwell (usando $\nabla\times(\nabla\times\mathbf{A}) = \nabla(\nabla\cdot\mathbf{A}) - \nabla^2\mathbf{A}$):
$$\nabla\left(\nabla\cdot\mathbf{A} + \frac{1}{c^2}\frac{\partial V}{\partial t}\right) - \nabla^2\mathbf{A} + \frac{1}{c^2}\frac{\partial^2\mathbf{A}}{\partial t^2} = \mu_0\mathbf{J}.$$
Agora imponha o gauge de Lorenz $\nabla\cdot\mathbf{A} = -\frac{1}{c^2}\frac{\partial V}{\partial t}$. O termo de gradiente na lei de Ampère-Maxwell se anula identicamente, deixando $\Box\mathbf{A} = -\mu_0\mathbf{J}$, enquanto a lei de Gauss imediatamente se torna $\nabla^2 V - \frac{1}{c^2}\frac{\partial^2 V}{\partial t^2} = -\rho/\varepsilon_0$. Além disso, sob transformações de Lorentz, $\partial_\mu A^\mu = \frac{1}{c^2}\partial_t V + \nabla\cdot\mathbf{A} = 0$ é manifestamente invariante relativisticamente!

## Exemplo resolvido

Considere os potenciais eletrodinâmicos $V(x, t) = 30 x - 12 t$ (volts) e $\mathbf{A}(x, t) = (5 x + 8 t)\hat{\mathbf{x}}\text{ V}\cdot\text{s/m}$ (com $x$ em metros, $t$ em segundos). Realize uma transformação de gauge com $\Lambda(x, t) = 4 x t\text{ V}\cdot\text{s}$. Calcule $E_x$ antes e depois da transformação.

1. Campo elétrico original:
$$E_x = -\frac{\partial V}{\partial x} - \frac{\partial A_x}{\partial t} = -30 - 8 = -38\text{ V/m}.$$
2. Potenciais transformados:
$$V' = V - \frac{\partial\Lambda}{\partial t} = (30x - 12t) - 4x = 26x - 12t, \qquad A_x' = A_x + \frac{\partial\Lambda}{\partial x} = (5x + 8t) + 4t = 5x + 12t.$$
3. Campo elétrico transformado:
$$E_x' = -\frac{\partial V'}{\partial x} - \frac{\partial A_x'}{\partial t} = -26 - 12 = -38\text{ V/m},$$
confirmando a invariância de gauge exata.
Verificação de unidades: $\partial V/\partial x$ tem unidade $\text{V/m}$, e $\partial A_x/\partial t$ tem unidade $(\text{V}\cdot\text{s/m})/\text{s} = \text{V/m}$.

## Casos limites e validade

- **Limite estático ($\partial/\partial t \to 0$):** $\mathbf{E} = -\nabla V$, o gauge de Lorenz se reduz ao gauge de Coulomb $\nabla\cdot\mathbf{A} = 0$ e as equações de onda se reduzem a equações de Poisson.
- **Compromisso entre gauge de Coulomb e gauge de Lorenz:** No gauge de Coulomb ($\nabla\cdot\mathbf{A} = 0$), $V$ satisfaz a equação de Poisson instantânea $\nabla^2 V = -\rho/\varepsilon_0$ (conveniente para física atômica não relativística), enquanto o gauge de Lorenz mantém a causalidade e a simetria relativística manifestas, tornando-se a escolha padrão para radiação e eletrodinâmica covariante.

### Erro comum

Aplicar a fórmula eletrostática $\mathbf{E} = -\nabla V$ sem o termo $-\partial\mathbf{A}/\partial t$ em problemas variáveis no tempo, ou mudar $\mathbf{A} \to \mathbf{A} + \nabla\Lambda$ sem fazer a mudança pareada de sinal oposto $V \to V - \partial\Lambda/\partial t$ (o que altera o campo elétrico físico).

## Conceitos relacionados

Esta aula se baseia em Potencial vetorial magnético e gauge de Coulomb e Equações de Maxwell na forma diferencial. Ela fornece a base para Potenciais retardados e propagação causal e Tensor relativístico do campo eletromagnético.

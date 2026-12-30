# Forças conservativas e energia potencial

A gravidade e as molas ideais compartilham uma notável propriedade de contabilidade: o trabalho que realizam entre dois pontos depende exclusivamente das posições inicial e final, nunca do caminho sinuoso percorrido entre elas. Como o trabalho ao longo de qualquer laço fechado se anula, podemos armazenar esse trabalho de forma limpa como uma função escalar de energia potencial $U(\mathbf{r})$ atribuída a cada ponto do espaço. Em contrapartida, o atrito e o arrasto de fluidos dissipam energia ao longo de cada laço e não admitem função de energia potencial.

## Definição

Um campo de forças $\mathbf{F}(\mathbf{r})$ ($\text{N}$) definido em uma região simplesmente conexa é conservativo se $\oint_C \mathbf{F}\cdot d\mathbf{r} = 0$ para todo laço fechado $C$ (equivalentemente $\nabla \times \mathbf{F} = \mathbf{0}$). Ele então deriva de uma energia potencial escalar $U(\mathbf{r})$ ($\text{J}$, dimensão $[M][L]^2[T]^{-2}$) por meio de
$$\mathbf{F}(\mathbf{r}) = -\nabla U(\mathbf{r}), \qquad \Delta U = U(\mathbf{r}_2) - U(\mathbf{r}_1) = -\int_{\mathbf{r}_1}^{\mathbf{r}_2} \mathbf{F}\cdot d\mathbf{r}.$$
Em uma dimensão, $F_x(x) = -dU/dx$, de modo que a força sempre aponta ladeira abaixo, na direção de menor energia potencial. Deslocar $U(\mathbf{r})$ por qualquer constante $U_0$ deixa $\mathbf{F}$ e todas as diferenças de energia $\Delta U$ inalteradas.

## Independência do caminho e teste do rotacional

Para uma força conservativa, mover uma partícula ao longo de dois caminhos distintos $C_1$ e $C_2$ de $A$ até $B$ produz trabalho idêntico $W_{C_1} = W_{C_2} = U(A) - U(B)$. Em coordenadas cartesianas, um campo plano suave $\mathbf{F} = (F_x, F_y)$ é conservativo em $\mathbb{R}^2$ se e somente se $\partial F_y/\partial x - \partial F_x/\partial y = 0$.

## Energias potenciais gravitacional e elástica

Próximo à superfície da Terra ($\mathbf{F}_g = -mg\hat{\mathbf{j}}$), $U_g(y) = mgy$ (escolhendo $U_g = 0$ em $y = 0$). Para uma mola hookeana ($F_s = -kx$), $U_s(x) = \frac{1}{2}kx^2$ (com $U_s = 0$ no equilíbrio $x = 0$). Para a gravitação universal ($F_r = -GMm/r^2$), $U_G(r) = -GMm/r$ (escolhendo $U_G \to 0$ quando $r \to \infty$).

## Recuperando a força a partir do gradiente da energia potencial

Dado qualquer potencial analítico $U(x, y, z)$, a diferenciação parcial produz imediatamente cada componente da força:
$$F_x = -\frac{\partial U}{\partial x}, \qquad F_y = -\frac{\partial U}{\partial y}, \qquad F_z = -\frac{\partial U}{\partial z}.$$

## Dedução

Suponha que $\mathbf{F} = -\nabla U$ em todo um domínio. Ao longo de qualquer caminho suave $\mathbf{r}(t)$ de $\mathbf{r}_1$ até $\mathbf{r}_2$, a regra da cadeia fornece $dU = \nabla U\cdot d\mathbf{r} = -\mathbf{F}\cdot d\mathbf{r}$. Integrando de $\mathbf{r}_1$ até $\mathbf{r}_2$, obtém-se
$$W_{1\to 2} = \int_{\mathbf{r}_1}^{\mathbf{r}_2} \mathbf{F}\cdot d\mathbf{r} = -\int_{\mathbf{r}_1}^{\mathbf{r}_2} dU = U(\mathbf{r}_1) - U(\mathbf{r}_2) = -\Delta U.$$
Se $\mathbf{r}_2 = \mathbf{r}_1$ (um laço fechado), $W = U(\mathbf{r}_1) - U(\mathbf{r}_1) = 0$. Além disso, para $U$ suave, a igualdade das derivadas parciais mistas garante que $(\nabla \times \mathbf{F})_z = \partial_x(-\partial_y U) - \partial_y(-\partial_x U) = 0$.

## Exemplo resolvido

Uma partícula se move em uma dimensão sob a energia potencial $U(x) = 3x^3 - 12x$ (em joules, com $x$ em metros). Encontre a força $F_x(x)$ em $x = 2\text{ m}$ e o trabalho realizado por essa força quando a partícula se desloca de $x_1 = 1\text{ m}$ até $x_2 = 3\text{ m}$.

Derive com o sinal de menos:
$$F_x(x) = -\frac{dU}{dx} = -(9x^2 - 12) = 12 - 9x^2.$$
Em $x = 2\text{ m}$, $F_x(2) = 12 - 9(4) = 12 - 36 = -24\text{ N}$ (apontando no sentido $-x$). Calcule $U$ nos extremos: $U(1) = 3(1) - 12(1) = -9\text{ J}$ e $U(3) = 3(27) - 12(3) = 81 - 36 = 45\text{ J}$. O trabalho realizado pela força conservativa é
$$W_{1\to 2} = U(1) - U(3) = -9 - 45 = -54\text{ J}.$$
Verificação dimensional: $dU/dx$ tem unidades $\text{J}/\text{m} = \text{N}$, e $U(1) - U(3)$ está em joules.

## Casos limites e validade

Onde $U(x)$ é plana ($dU/dx = 0$), a força se anula ($F_x = 0$). Somar $+100\text{ J}$ a $U(x)$ deixa tanto $F_x(2) = -24\text{ N}$ quanto $W_{1\to 2} = -54\text{ J}$ completamente inalterados. Forças dependentes da velocidade (arrasto, forças magnéticas de Lorentz) e forças dependentes do tempo não podem ser escritas como $-\nabla U(\mathbf{r})$; em um domínio perfurado com um buraco, $\nabla \times \mathbf{F} = \mathbf{0}$ sozinho é insuficiente se a circulação em torno do buraco for não nula.

### Erro comum

Os estudantes frequentemente omitem o sinal de menos em $F_x = -dU/dx$ ou escrevem $W = U_2 - U_1$ em vez de $W = U_1 - U_2$. Lembre-se de que, quando uma pedra cai, a gravidade realiza trabalho positivo enquanto a energia potencial gravitacional diminui ($\Delta U < 0$), confirmando $W = -\Delta U$.

## Conceitos relacionados

Esta aula se baseia em Trabalho mecânico e o teorema trabalho-energia, Testando um campo para um potencial e Gradiente de uma função de várias variáveis. Ela conduz a Conservação da energia mecânica e pontos de retorno e Gravitação newtoniana e lei de Gauss para a gravidade.

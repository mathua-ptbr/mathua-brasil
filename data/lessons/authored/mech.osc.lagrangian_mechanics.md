# Mecânica lagrangiana para sistemas físicos

Joseph-Louis Lagrange reformulou toda a mecânica clássica em torno de uma única função escalar — a lagrangiana $L = T - U$, energia cinética menos energia potencial — eliminando diagramas vetoriais de corpo livre e forças de vínculo desconhecidas de uma só vez. Seja para deduzir o movimento de um pêndulo pendurado em um carrinho em movimento, de uma conta em um cone giratório ou de uma órbita planetária em coordenadas polares, as equações de Euler-Lagrange assumem exatamente a mesma forma invariante por coordenadas em qualquer sistema de coordenadas generalizadas.

## Definição

Para um sistema mecânico holonômico conservativo com $n$ coordenadas generalizadas $q = (q_1, \dots, q_n)$ e velocidades generalizadas $\dot{q} = (\dot{q}_1, \dots, \dot{q}_n)$, a lagrangiana ($\text{J}$, dimensão $[M][L]^2[T]^{-2}$) é $L(q, \dot{q}, t) = T(q, \dot{q}, t) - U(q, t)$. O funcional de ação é $S[q] = \int_{t_1}^{t_2} L(q, \dot{q}, t)\,dt$ ($\text{J}\cdot\text{s}$). O princípio de Hamilton ($\delta S = 0$ com extremos fixos) fornece as equações de Euler-Lagrange:
$$\frac{d}{dt}\!\left(\frac{\partial L}{\partial \dot{q}_j}\right) - \frac{\partial L}{\partial q_j} = 0 \qquad (j = 1, \dots, n).$$
Aqui $p_j = \partial L/\partial \dot{q}_j$ é o momento generalizado (canônico) conjugado a $q_j$.

## Construindo a lagrangiana em coordenadas generalizadas

Escrever $L = T - U$ exige apenas quadrados de velocidades escalares (nunca acelerações!) e energias potenciais escalares. Em coordenadas polares, $L = \frac{1}{2}m(\dot{r}^2 + r^2\dot{\theta}^2) - U(r, \theta)$. Para um sistema composto como uma máquina de Atwood com coordenada $x$, $L = \frac{1}{2}(m_1 + m_2)\dot{x}^2 + (m_2 - m_1)gx$.

## Momentos canônicos e equações de movimento de Euler-Lagrange

Derivar $L$ em relação a $\dot{q}_j$ fornece o momento canônico $p_j$ (momento linear $m\dot{x}$ para $x$ cartesiano, momento angular $mr^2\dot{\theta}$ para $\theta$ polar). Aplicar $\frac{d}{dt}(\partial L/\partial \dot{q}_j) = \partial L/\partial q_j$ produz diretamente as equações de movimento de segunda ordem exatas, sem desenhar uma única força de reação.

## Sistemas acoplados com vínculos sem forças de reação

Para um pêndulo de massa $m$ e comprimento $\ell$ pendurado em um carrinho sem atrito de massa $M$ na posição $x$, escrever $T$ e $U$ em $(x, \theta)$ fornece automaticamente as equações de aceleração acopladas — resolvendo em cinco linhas o que exige páginas de eliminação de tração em diagramas de forças newtonianos.

## Dedução

Varie a ação $S[q] = \int_{t_1}^{t_2} L(q, \dot{q}, t)\,dt$ por $q_j(t) \to q_j(t) + \delta q_j(t)$ com extremos fixos $\delta q_j(t_1) = \delta q_j(t_2) = 0$:
$$\delta S = \int_{t_1}^{t_2} \sum_{j=1}^{n} \left(\frac{\partial L}{\partial q_j}\delta q_j + \frac{\partial L}{\partial \dot{q}_j}\delta\dot{q}_j\right)dt.$$
Integre o segundo termo por partes usando $\delta\dot{q}_j = d(\delta q_j)/dt$; o termo de fronteira $[\frac{\partial L}{\partial \dot{q}_j}\delta q_j]_{t_1}^{t_2}$ se anula:
$$\delta S = \int_{t_1}^{t_2} \sum_{j=1}^{n} \left(\frac{\partial L}{\partial q_j} - \frac{d}{dt}\frac{\partial L}{\partial \dot{q}_j}\right)\delta q_j\,dt = 0.$$
Como os $\delta q_j(t)$ são independentes e arbitrários em $(t_1, t_2)$, cada colchete do integrando deve se anular identicamente.

## Exemplo resolvido

Considere uma máquina de Atwood com massas $m_1 = 4\text{ kg}$ e $m_2 = 6\text{ kg}$ ($g = 10\text{ m/s}^2$) parametrizada pelo deslocamento descendente $x$ de $m_2$ (de modo que $m_1$ sobe $x$). Construa $L(x, \dot{x})$, encontre o momento canônico $p_x$ e deduza $\ddot{x}$.

A energia cinética é $T = \frac{1}{2}m_1\dot{x}^2 + \frac{1}{2}m_2\dot{x}^2 = \frac{1}{2}(4 + 6)\dot{x}^2 = 5\dot{x}^2$. A energia potencial é $U = m_1 g x - m_2 g x = (4 - 6)(10)x = -20x$. Assim, $L = T - U = 5\dot{x}^2 + 20x$. Calcule as derivadas:
$$p_x = \frac{\partial L}{\partial\dot{x}} = 10\dot{x}, \qquad \frac{\partial L}{\partial x} = 20\text{ N}.$$
A equação de Euler-Lagrange fornece $\frac{d}{dt}(10\dot{x}) = 20 \implies 10\ddot{x} = 20 \implies \ddot{x} = 2\text{ m/s}^2$, coincidindo com $g(m_2 - m_1)/(m_1 + m_2) = 10(2)/10 = 2\text{ m/s}^2$ sem nunca introduzir a tração $T$.

## Casos limites e validade

Adicionar qualquer derivada total em relação ao tempo $dF(q, t)/dt$ a $L$ altera a ação apenas por um termo de fronteira constante $F(t_2) - F(t_1)$ e deixa as equações de Euler-Lagrange completamente inalteradas. Quando forças generalizadas não conservativas $Q_j^{\text{nc}}$ atuam, o lado direito se torna $\frac{d}{dt}(\partial L/\partial \dot{q}_j) - \partial L/\partial q_j = Q_j^{\text{nc}}$.

### Erro comum

Os estudantes frequentemente escrevem $L = T + U$ (energia mecânica total) em vez de $L = T - U$, invertendo o sinal de toda força conservativa e transformando um oscilador harmônico restaurador em uma explosão exponencial descontrolada! Sempre verifique $L = T - U$ em uma mola unidimensional: $\frac{d}{dt}(m\dot{x}) - (-kx) = m\ddot{x} + kx = 0$.

## Conceitos relacionados

Esta aula se baseia em Coordenadas generalizadas e trabalho virtual e na Equação variacional de Euler-Lagrange. Ela prepara Coordenadas cíclicas e leis de conservação físicas e Dinâmica hamiltoniana e espaço de fase.

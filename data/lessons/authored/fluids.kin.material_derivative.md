# Derivada material e aceleração convectiva

Uma partícula de fluido altera uma propriedade porque o tempo passa em posição fixa e porque a partícula se move para regiões onde a propriedade difere. A derivada material combina ambos os efeitos: $D/Dt = \partial/\partial t + (\mathbf{u}\cdot\nabla)$. Aplicada à velocidade, ela produz a aceleração que entra na segunda lei de Newton para um contínuo e na equação do momento de Cauchy.

## Derivada material de um campo escalar

Para um campo escalar $\phi(\mathbf{x},t)$ a derivada material é
$$\frac{D\phi}{Dt} = \frac{\partial\phi}{\partial t} + \mathbf{u}\cdot\nabla\phi.$$
O primeiro termo é a taxa local em um ponto fixo e o segundo é a taxa convectiva causada pelo movimento através do gradiente espacial. Em uma dimensão com $\phi(x,t) = Ax + Bt$, $A = 3\text{ kg/m}^4$, $B = 4\text{ kg/(m}^3\text{s)}$ e $u = 5\text{ m/s}$, a derivada material é $D\phi/Dt = B + uA = 4 + 15 = 19\text{ kg/(m}^3\text{s)}$.

## Aceleração convectiva em um escoamento permanente

Para escoamento permanente a derivada material da velocidade se reduz à aceleração convectiva
$$\mathbf{a} = (\mathbf{u}\cdot\nabla)\mathbf{u}.$$
Em uma dimensão isso é $a = u\,du/dx$. Para $u(x) = ax + b$ com $a = 0.5\text{ s}^{-1}$, $b = 2\text{ m/s}$ e $x = 4\text{ m}$, $du/dx = a = 0.5\text{ s}^{-1}$ e $u = 4\text{ m/s}$, logo $a_c = u\,du/dx = 2.00\text{ m/s}^2$. Ainda que o campo de velocidade seja permanente, partículas individuais aceleram ao se moverem para regiões mais rápidas.

## Aceleração material em duas e três dimensões

Em várias dimensões cada componente satisfaz $a_i = \partial_t u_i + u_j\,\partial_j u_i$ com a convenção de soma sobre índices repetidos. Para o escoamento de estagnação plano incompressível $\mathbf{u} = (ax, -ay)$ com $a = 0.2\text{ s}^{-1}$, as componentes são $a_x = a^2 x$ e $a_y = a^2 y$, logo em $(x,y) = (3,4)\text{ m}$ o módulo da aceleração é $a^2\sqrt{x^2+y^2} = 0.20\text{ m/s}^2$. O escoamento é irrotacional e permanente, mas sua aceleração aponta radialmente para fora com módulo constante sobre círculos.

## Definições e equações governantes

Escreva $\mathbf{x}(\mathbf{X},t)$ para a posição da partícula e $\phi(\mathbf{x}(\mathbf{X},t),t)$ para uma propriedade carregada por essa partícula. Derivando em relação ao tempo com rótulo material fixo $\mathbf{X}$ obtém-se $D\phi/Dt = \partial_t\phi + (\partial\phi/\partial x_i)(\partial x_i/\partial t) = \partial_t\phi + u_i\partial_i\phi$. Para as componentes da velocidade, $a_i = Du_i/Dt = \partial_t u_i + u_j\partial_j u_i$. O termo local $\partial_t u_i$ é medido por uma sonda fixa; o termo convectivo responde pelo movimento através de um campo que varia espacialmente. Para o escoamento de estagnação incompressível $u_x = ax$ e $u_y = -ay$, a continuidade exige $\partial_x u_x + \partial_y u_y = a - a = 0$, e a aceleração se reduz a $(a^2x, a^2y)$.

## Dedução

Aplique a regra do produto à derivada temporal ao longo de um caminho parametrizado por $t$: $d\phi/dt = \phi_t + \phi_x\dot x + \phi_y\dot y + \phi_z\dot z$. Como $\dot{\mathbf{x}} = \mathbf{u}$, isso é exatamente a derivada material. Para o campo linear unidimensional $u = ax + b$, a aceleração da partícula é $du/dt = (du/dx)(dx/dt) = a(ax+b)$, o que decorre tanto da regra da cadeia quanto da integração do caminho. Na forma vetorial a aceleração convectiva $(\mathbf{u}\cdot\nabla)\mathbf{u}$ é não linear na velocidade, e é por isso que mesmo as equações de Euler e de Navier-Stokes permanentes continuam não lineares.

## Exemplo resolvido

Um campo de velocidade permanente é $u(x) = 0.5x + 2$ com $x$ em m e $u$ em m/s. Encontre a aceleração de uma partícula em $x = 4\text{ m}$ e compare com a derivada local medida por uma sonda fixa.
1. Velocidade no ponto: $u = 0.5(4) + 2 = 4\text{ m/s}$.
2. Gradiente de velocidade: $du/dx = 0.5\text{ s}^{-1}$.
3. Aceleração convectiva: $a = u\,du/dx = 4 \times 0.5 = 2\text{ m/s}^2$.
4. Derivada local: $\partial u/\partial t = 0$ porque o campo é permanente. A partícula ainda acelera a $2\text{ m/s}^2$ enquanto se move para $x$ maiores.

## Contraexemplo

Para o campo $\phi(x,t) = 3x + 4t$ com $u = 5\text{ m/s}$ uniforme, calcular apenas $\partial\phi/\partial t = 4$ fornece somente a taxa local. Ao longo de um caminho de partícula $x = x_0 + 5t$, a taxa total é $d\phi/dt = 3(5) + 4 = 19\text{ kg/(m}^3\text{s)}$, que não é 4. Tratar a derivada parcial como derivada material é um contraexemplo sempre que $u\,\nabla\phi \ne 0$.

## Erro comum

Os estudantes frequentemente somam o termo convectivo $u\,\partial u/\partial x$ à aceleração local mesmo quando o escoamento é unidimensional e permanente, caso em que o termo local é zero, ou esquecem que a aceleração convectiva é não linear e, portanto, exige a velocidade no ponto que está sendo avaliado. Em várias dimensões, omitir qualquer componente de $\mathbf{u}\cdot\nabla$ perde aceleração real.

## Conceitos relacionados

Esta aula se apoia nas descrições lagrangiana e euleriana do escoamento e na regra da cadeia para várias variáveis. Ela fornece a base para o teorema do transporte de Reynolds, a equação do momento de Cauchy e as equações de Euler e de Navier-Stokes.

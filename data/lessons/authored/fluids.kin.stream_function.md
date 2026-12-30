# Função de corrente incompressível em duas dimensões

Para escoamento plano incompressível, a equação da continuidade $\partial u/\partial x + \partial v/\partial y = 0$ garante a existência de uma função de corrente escalar $\psi(x,y)$ com $u = \partial\psi/\partial y$ e $v = -\partial\psi/\partial x$. As linhas de corrente são curvas de nível $\psi = \text{const}$, a diferença de $\psi$ entre duas linhas de corrente é igual à vazão volumétrica por unidade de profundidade, e a vorticidade é $-\nabla^2\psi$. A função de corrente existe em duas dimensões e em escoamento com simetria axial com uma convenção apropriada de rotação, mas não em geral em três dimensões.

## Função de corrente e componentes da velocidade

Os sinais em $u = \partial\psi/\partial y$, $v = -\partial\psi/\partial x$ garantem que $\partial u/\partial x + \partial v/\partial y = \partial^2\psi/\partial x\partial y - \partial^2\psi/\partial x\partial y = 0$ identicamente. Para $\psi = 2xy + 0,5y^2$ em m²/s com $x,y$ em m, $u = 2x + y$, então em $(x,y) = (1,2)\text{ m}$ a velocidade horizontal é $u = 2 + 2 = 4\text{ m/s}$. A componente vertical é $v = -2y = -4\text{ m/s}$ no mesmo ponto. Todo conjunto de nível de $\psi$ é tangente à velocidade porque $\mathbf{u}\cdot\nabla\psi = u(\partial_x\psi) + v(\partial_y\psi) = -uv + vu = 0$.

## Vazão entre linhas de corrente

O fluxo volumétrico por unidade de profundidade através de uma curva que une dois pontos A e B é $Q = |\psi_B - \psi_A|$, porque o fluxo através de um pequeno segmento é igual à variação da função de corrente ao longo dele. Para $\psi = ay + by^2$ com $a = 3\text{ m/s}$ e $b = 0,5\text{ s}^{-1}$, a vazão entre $y_1 = 1\text{ m}$ e $y_2 = 3\text{ m}$ é
$$Q = |\psi(y_2) - \psi(y_1)| = |3(3-1) + 0,5(9-1)| = |6 + 4| = 10\text{ m}^2/\text{s}.$$
O valor absoluto fornece o módulo do fluxo; o sinal da diferença registra a direção do escoamento em relação à orientação escolhida.

## Função de corrente em coordenadas polares

Em coordenadas polares, $v_r = (1/r)\partial\psi/\partial\theta$ e $v_\theta = -\partial\psi/\partial r$. A superposição de um escoamento uniforme ao longo de x e uma fonte pontual na origem tem $\psi = Ur\sin\theta + (m/(2\pi))\theta$, onde $m$ é a intensidade da fonte em m²/s. Então $v_r = U\cos\theta + m/(2\pi r)$. Para $U = 10\text{ m/s}$, $m = 20\text{ m}^2/\text{s}$, $r = 2\text{ m}$ e $\theta = 60^\circ$, $v_r = 10(0,5) + 20/(4\pi) = 6,59\text{ m/s}$. O termo logarítmico do ângulo é multivalente em torno da origem, e é assim que uma fonte pontual injeta volume.

## Definições e equações governantes

Para um campo de velocidade incompressível bidimensional $\mathbf{u} = (u,v)$, a função de corrente $\psi$ satisfaz $u = \partial\psi/\partial y$ e $v = -\partial\psi/\partial x$. Sua existência decorre da identidade pontual $\nabla\cdot(\partial_y\psi, -\partial_x\psi) = 0$ e, reciprocamente, qualquer campo plano suave com divergência nula em um domínio simplesmente conexo admite tal $\psi$ a menos de uma constante aditiva. Os conjuntos de nível $\psi = c$ são linhas de corrente. A diferença $\psi(x_2,y_2) - \psi(x_1,y_1)$ é igual ao fluxo integrado por unidade de profundidade através de qualquer curva que una os dois pontos; para um segmento horizontal de $y_1$ a $y_2$ com x fixo, isso se reduz a $\int u\,dy$. A vorticidade é $\omega_z = \partial v/\partial x - \partial u/\partial y = -\nabla^2\psi$, de modo que o escoamento irrotacional é harmônico $\nabla^2\psi = 0$. Em coordenadas polares, a regra da cadeia fornece $v_r = (1/r)\partial_\theta\psi$ e $v_\theta = -\partial_r\psi$.

## Dedução

Diferencie $\psi(x,y)$ pela diferencial total $d\psi = \psi_x dx + \psi_y dy = -v\,dx + u\,dy$. Ao longo de uma linha de corrente, $d\psi = 0$ fornece $dy/dx = v/u$, que é a equação da inclinação da linha de corrente. Através de uma curva $C$ de A até B, o fluxo através da curva é $\int_C (u\,n_x + v\,n_y)\,ds$ com normal externa $(n_x,n_y) = (dy,-dx)/ds$ para uma curva orientada. Substituindo $u = \psi_y$ e $v = -\psi_x$, obtém-se o integrando $\psi_y\,dy + \psi_x\,dx = d\psi$, de modo que a integral é $\psi_B - \psi_A$. Aplicando as mesmas derivadas em coordenadas polares a $\psi(r,\theta)$, obtém-se $v_r = (1/r)\psi_\theta$ e $v_\theta = -\psi_r$, e calculando o rotacional desse campo obtém-se $\omega_z = -(1/r)[\partial_r(r\psi_r) + (1/r)\psi_{\theta\theta}]$.

## Exemplo resolvido

Um escoamento plano incompressível tem função de corrente $\psi = 2xy + 0,5y^2$ em m²/s. Encontre a velocidade em $(1,2)\text{ m}$ e a vazão por unidade de profundidade entre as linhas de corrente $y = 1\text{ m}$ e $y = 3\text{ m}$ para a função de corrente associada $\psi_1 = 3y + 0,5y^2$.
1. Componentes da velocidade: $u = \partial_y\psi = 2x + y = 2(1) + 2 = 4\text{ m/s}$ e $v = -\partial_x\psi = -2y = -4\text{ m/s}$.
2. Vazão: $\psi_1(3) = 9 + 4,5 = 13,5\text{ m}^2/\text{s}$ e $\psi_1(1) = 3 + 0,5 = 3,5\text{ m}^2/\text{s}$, então $Q = |13,5 - 3,5| = 10\text{ m}^2/\text{s}$.
3. Verificação da continuidade: $\partial_x u + \partial_y v = 0 - 0 = 0$ para $\psi_1$.
As unidades da função de corrente e do fluxo por unidade de profundidade coincidem, ou seja, comprimento ao quadrado por tempo.

## Contraexemplo

Tome $\psi = x^2$ em um escoamento plano. Ela define $u = 0$ e $v = -2x$, que tem divergência nula e, portanto, é um campo incompressível válido; as linhas de corrente são retas verticais $x = \text{const}$. Um estudante que afirma que toda função de corrente deve ser harmônica é refutado porque $\nabla^2\psi = 2 \ne 0$, de modo que esse escoamento é rotacional com $\omega_z = -2\text{ s}^{-1}$. A existência da função de corrente exige incompressibilidade, não irrotacionalidade; a harmonicidade é a condição extra para escoamento irrotacional.

## Erro comum

Esquecer o sinal de menos em $v = -\partial\psi/\partial x$ inverte a velocidade vertical e muda o sinal da circulação. Outro erro comum é subtrair valores da função de corrente sem tomar o valor absoluto quando um fluxo com sinal não é solicitado, ou esquecer que $\psi$ tem unidades de área por tempo e que a fórmula do fluxo fornece a vazão por unidade de profundidade em 2D. Não se pode construir uma função de corrente para um escoamento tridimensional geral porque um único escalar não consegue codificar duas restrições de divergência independentes.

## Conceitos relacionados

Esta aula se baseia em Linhas de corrente, trajetórias e linhas de emissão e em Divergente de um campo vetorial. Ela fornece a base para escoamento potencial, potenciais complexos e a formulação vorticidade-função de corrente.

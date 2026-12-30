# Torção elástica de eixos e função de tensão de Prandtl

A torção de Saint-Venant descreve uma barra elástica prismática torcida por conjugados nas extremidades. Para um eixo circular, as seções transversais planas giram rigidamente e a tensão de cisalhamento varia linearmente com o raio, produzindo expressões de forma fechada para o ângulo de torção e a tensão máxima. Para seções transversais não circulares, o problema é governado pela função de tensão de Prandtl, que satisfaz uma equação de Poisson no interior da seção transversal com valores nulos na fronteira. A analogia da membrana visualiza a função de tensão como uma membrana defletida sob pressão, dando intuição para a rigidez e a concentração de tensões.

## Tensão de cisalhamento torcional em um eixo circular

Para um eixo circular maciço de raio $R$ transmitindo torque $T$, o segundo momento polar de área é $J = \pi R^4/2$ e a tensão de cisalhamento máxima ocorre na superfície externa:
$$\tau_{\max} = \frac{TR}{J} = \frac{2T}{\pi R^3}.$$
Para $T = 1000\text{ N m}$ e $R = 20\text{ mm} = 0,020\text{ m}$, $\tau_{\max} = 2(1000)/[\pi(0,020)^3] = 7,96\times10^7\text{ Pa} = 79,58\text{ MPa}$. A tensão de cisalhamento é nula no centro e linear no raio. O momento polar $J$ difere do momento de área $I$ usado na flexão; para um círculo, $J = 2I$.

## Ângulo de torção de um eixo elástico

O ângulo de torção ao longo de um eixo de comprimento $L$ com torque constante $T$ e módulo de cisalhamento $G$ é
$$\phi = \frac{TL}{GJ},\qquad J = \frac{\pi R^4}{2}.$$
Para $T = 1000\text{ N m}$, $L = 2,0\text{ m}$, $G = 80\text{ GPa}$ e $R = 20\text{ mm}$, $J = \pi(0,02)^4/2 = 2,513\times10^{-7}\text{ m}^4$, $GJ = 2,011\times10^4\text{ N m}^2$, e $\phi = 2000/(2,011\times10^4) = 0,0995\text{ rad} = 5,70^\circ$. A torção é proporcional ao torque e ao comprimento e inversamente proporcional à quarta potência do raio, de modo que um eixo com o dobro do raio torce dezesseis vezes menos para o mesmo torque.

## Rigidez torcional e a função de tensão de Prandtl

O produto $GJ$ é a rigidez torcional. Para uma seção transversal circular, a função de tensão de Prandtl é $\psi = G\theta(R^2 - r^2)/2$, onde $\theta$ é a torção por unidade de comprimento. Ela se anula na fronteira $r = R$, satisfaz $\nabla^2\psi = -2G\theta$ no interior, e o torque é $T = 2\int_A \psi\,dA = G\theta\,\pi R^4/2$. Com $G = 80\text{ GPa}$ e $R = 20\text{ mm}$, $GJ = G\pi R^4/2 = 20,11\text{ kN m}^2$. Para uma seção não circular, a função de Prandtl tem a mesma equação de Poisson e condição de fronteira nula, o que justifica a analogia da membrana e mostra que o eixo circular maximiza a rigidez torcional para uma dada área de seção transversal.

## Definições e equações governantes

Para um eixo prismático torcido em torno de seu eixo z, o campo de deslocamentos é $u_x = -\theta z y$, $u_y = \theta z x$ mais o empenamento axial $u_z = \theta\,\phi(x,y)$ para seções não circulares, onde $\theta$ é a torção por unidade de comprimento. Para um eixo circular o empenamento é nulo, e as únicas componentes de deformação não nulas são $\gamma_{xz} = \partial u_x/\partial z + \partial u_z/\partial x = -\theta y$ e $\gamma_{yz} = \theta x$. Então $\tau_{xz} = -G\theta y$ e $\tau_{yz} = G\theta x$, de modo que $\tau = G\theta r$ com $\tau_{\max} = G\theta R = TR/J$ e $T = \int (x\tau_{yz} - y\tau_{xz})dA = G\theta\int r^2 dA = G\theta J$. Para uma seção transversal geral, define-se a função de tensão de Prandtl $\psi$ de modo que $\tau_{xz} = \theta\partial\psi/\partial y$ e $\tau_{yz} = -\theta\partial\psi/\partial x$. O equilíbrio é satisfeito identicamente, e a compatibilidade fornece $\nabla^2\psi = -2G\theta$ no interior da seção transversal com $\psi = 0$ em sua fronteira. O torque é $T = 2\int_A\psi\,dA$, de modo que a rigidez torcional é $GJ = T/\theta$. A analogia da membrana identifica $\psi$ com a deflexão transversal de uma membrana esticada sob pressão uniforme cuja fronteira é fixada ao contorno da seção transversal; o volume envolvido se assemelha ao torque e a inclinação da membrana se assemelha à tensão de cisalhamento. Seções circulares envolvem a maior área para um dado perímetro e minimizam a concentração de tensões.

## Dedução

Para um eixo circular, comece com o deslocamento de pequenas deformações $u_x = -\theta z y$, $u_y = \theta z x$. Calcule $\gamma_{xz} = \partial_z u_x + \partial_x u_z$; para um círculo o empenamento $u_z = 0$ dá $\gamma_{xz} = -\theta y$ e $\gamma_{yz} = \theta x$. As componentes da tensão de cisalhamento são $\tau_{xz} = G\gamma_{xz}$ e $\tau_{yz} = G\gamma_{yz}$, com módulo $\tau = G\theta\sqrt{x^2+y^2} = G\theta r$. O torque resultante em torno do eixo é $T = \int_A (x\tau_{yz} - y\tau_{xz})dA = G\theta\int_A (x^2+y^2)dA = G\theta J$; para um disco $J = \int_0^R r^2(2\pi r\,dr) = \pi R^4/2$. Dividindo por $\theta$ obtém-se $GJ = G\pi R^4/2$. Na fibra externa $r = R$, $\tau_{\max} = G\theta R = (T/J)R = 2T/(\pi R^3)$. A torção ao longo do comprimento $L$ é $\phi = \theta L = TL/(GJ)$. Para uma seção geral, definem-se as tensões por meio de $\psi$ de modo que o equilíbrio seja automático, e substitui-se na compatibilidade de deformações para obter a equação de Poisson $\nabla^2\psi = -2G\theta$ com dados de fronteira nulos; a analogia da membrana de Prandtl segue então da equação de deflexão da membrana $\nabla^2 w = -p/\sigma$ com borda fixa.

## Exemplo resolvido

Um eixo circular maciço de raio $20\text{ mm}$ e comprimento $2,0\text{ m}$ com $G = 80\text{ GPa}$ suporta um torque de $1000\text{ N m}$. Encontre a tensão de cisalhamento máxima, o ângulo de torção e a rigidez torcional.
1. Momento polar: $J = \pi(0,020)^4/2 = 2,513\times10^{-7}\text{ m}^4$.
2. Tensão de cisalhamento máxima: $\tau_{\max} = 2T/(\pi R^3) = 2000/(\pi \times 8\times10^{-6}) = 79,58\text{ MPa}$.
3. Rigidez torcional: $GJ = (80\times10^9)(2,513\times10^{-7}) = 2,011\times10^4\text{ N m}^2 = 20,11\text{ kN m}^2$.
4. Ângulo de torção: $\phi = TL/(GJ) = (1000)(2,0)/(2,011\times10^4) = 0,0995\text{ rad} = 5,70^\circ$.
A torção está bem abaixo de um radiano, consistente com a elasticidade linear de pequenas deformações.

## Contraexemplo

Um estudante aplica a fórmula do eixo circular $\tau_{\max} = TR/J$ a um tubo quadrado de parede fina usando o momento polar $J$ de um círculo de mesma área e prevê cisalhamento uniforme. Em um tubo não circular, o empenamento e a concentração de tensões de cisalhamento invalidam a solução circular; a tensão de cisalhamento se anula nos cantos de uma seção quadrada na solução de Prandtl e atinge seu máximo nos pontos médios dos lados, de modo que a fórmula circular erra tanto o módulo quanto a localização. De modo semelhante, um eixo circular carregado por torção não tem tensão normal axial; em um eixo retangular com empenamento restringido, a torção restringida pode gerar tensões normais que a torção de Saint-Venant com empenamento livre ignora.

## Erro comum

Usar o segundo momento de flexão $I = \pi R^4/4$ em vez do segundo momento polar $J = \pi R^4/2$ reduz pela metade a torção prevista e dobra a tensão prevista. Esquecer de converter a torção por unidade de comprimento em torção total ao longo do comprimento L, ou misturar segundos de arco, radianos e graus na mesma fórmula, produz erros de unidade. Para um eixo vazado, usar apenas o raio externo superestima $J$; a expressão correta é $J = \pi(R_o^4 - R_i^4)/2$. Por fim, a tensão de cisalhamento máxima em um eixo circular está na superfície, não no centro, onde é nula.

## Conceitos relacionados

Esta aula se baseia na função de tensão de Airy, tensão plana e deformação plana e relações tensão-deformação de cisalhamento. Ela fornece a base para o projeto de eixos de transmissão de potência, a analogia da membrana de Prandtl e problemas de torção não circular.

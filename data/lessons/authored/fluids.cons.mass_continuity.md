# Equação da continuidade para a conservação de massa

A massa não é criada nem destruída na mecânica do contínuo, exceto em fontes especificadas. Expressar a conservação de massa para um volume de controle infinitesimal resulta na equação da continuidade, que relaciona as variações de densidade ao divergente do fluxo de massa. No escoamento incompressível, ela se reduz a $\nabla\cdot\mathbf{u} = 0$, restringindo o campo de velocidades independentemente da pressão.

## Continuidade em escoamento unidimensional permanente

Para escoamento permanente através de um tubo de corrente com propriedades uniformes em cada seção transversal, a conservação de massa exige $\rho_1 A_1 v_1 = \rho_2 A_2 v_2$. Para um líquido incompressível com diâmetros circulares de tubulação $d_1 = 100\text{ mm}$ e $d_2 = 50\text{ mm}$ e velocidade de entrada $v_1 = 2\text{ m/s}$, a velocidade de saída é
$$v_2 = v_1\left(\frac{d_1}{d_2}\right)^2 = 2\left(\frac{100}{50}\right)^2 = 8,00\text{ m/s}.$$
Reduzir o diâmetro à metade multiplica a velocidade por quatro, pois a área varia com o quadrado do diâmetro. Essa relação pressupõe escoamento permanente, perfis uniformes e contribuições de ramificações desprezíveis.

## Equação da continuidade na forma diferencial

Para um fluido compressível, a equação da continuidade diferencial é
$$\frac{\partial\rho}{\partial t} + \nabla\cdot(\rho\mathbf{u}) = 0.$$
Para densidade constante, ela se torna $\partial u/\partial x + \partial v/\partial y + \partial w/\partial z = 0$. Para um campo de velocidade linear diagonal $u = 0,2x$, $v = -0,1y$ e $w = 0,05z$ com coordenadas em m e velocidades em m/s, o divergente é $0,2 - 0,1 + 0,05 = 0,15\text{ s}^{-1}$, de modo que um escoamento de densidade constante com esse campo não seria incompressível; um fluido ali deve expandir-se ou diminuir de densidade a essa taxa volumétrica.

## Continuidade não permanente e variação de densidade

Para um tanque bem misturado de volume fixo $V$, a equação da continuidade integral fornece $d(\rho V)/dt = \dot m_{\mathrm{in}} - \dot m_{\mathrm{out}}$, logo $d\rho/dt = (\dot m_{\mathrm{in}} - \dot m_{\mathrm{out}})/V$ quando $V$ é constante. Com $V = 5\text{ m}^3$, $\dot m_{\mathrm{in}} = 2,0\text{ kg/s}$ e $\dot m_{\mathrm{out}} = 1,5\text{ kg/s}$, a densidade aumenta a
$$\frac{d\rho}{dt} = \frac{2,0 - 1,5}{5} = 0,100\text{ kg/(m}^3\text{s)}.$$
A relação exige densidade uniforme no interior do tanque e paredes rígidas, de modo que o termo de volume se anule.

## Definições e equações governantes

Seja $\rho(\mathbf{x},t)$ a densidade de massa e $\mathbf{u}(\mathbf{x},t)$ a velocidade. A conservação de massa em um volume de controle fixo é escrita como $d/dt\int_V\rho\,dV + \oint_{\partial V}\rho\mathbf{u}\cdot\mathbf{n}\,dA = 0$. Aplicando o teorema da divergência e exigindo que o resultado valha para todo volume pequeno, obtém-se a equação local $\partial\rho/\partial t + \nabla\cdot(\rho\mathbf{u}) = 0$, ou, equivalentemente, $D\rho/Dt + \rho\nabla\cdot\mathbf{u} = 0$ usando a derivada material. Um fluido é incompressível quando $D\rho/Dt = 0$, o que força $\nabla\cdot\mathbf{u} = 0$; nesse caso, a densidade é constante ao longo das trajetórias das partículas e, para um fluido homogêneo, constante em toda parte. Para escoamento permanente unidimensional em tubo de corrente com seções uniformes, a integração ao longo do tubo fornece $\rho A v = \text{constante}$.

## Dedução

Comece com o balanço integral sobre um volume fixo arbitrário $V$: a taxa de variação da massa no interior mais o fluxo líquido de massa para fora é zero. Aplicando o teorema da divergência à integral de superfície, obtém-se $\int_V[\partial_t\rho + \nabla\cdot(\rho\mathbf{u})]\,dV = 0$. Como $V$ é arbitrário e o integrando é contínuo, o colchete deve se anular: $\partial_t\rho + \rho\nabla\cdot\mathbf{u} + \mathbf{u}\cdot\nabla\rho = 0$. Expandindo a derivada material $D\rho/Dt = \partial_t\rho + \mathbf{u}\cdot\nabla\rho$, obtém-se $D\rho/Dt = -\rho\nabla\cdot\mathbf{u}$, mostrando que um divergente positivo dilui a densidade. Para uma tubulação circular, $A = \pi d^2/4$, logo a razão $A_1/A_2 = (d_1/d_2)^2$ e $v_2 = v_1(d_1/d_2)^2$ para densidade igual. Para um tanque de volume constante, o termo de armazenamento é $V\,d\rho/dt$ e os termos de fluxo são as vazões mássicas.

## Exemplo resolvido

Uma tubulação contrai de diâmetro $100\text{ mm}$ para $50\text{ mm}$ e transporta água a $2\text{ m/s}$. Determine a velocidade de saída. Em seguida, calcule $\nabla\cdot\mathbf{u}$ para $\mathbf{u} = (0,2x, -0,1y, 0,05z)\text{ m/s}$ e o crescimento de densidade em um tanque de $5\text{ m}^3$ que recebe $2,0\text{ kg/s}$ e descarrega $1,5\text{ kg/s}$.
1. Razão de áreas: $A_1/A_2 = (100/50)^2 = 4$, logo $v_2 = 2 \times 4 = 8,00\text{ m/s}$.
2. Divergente: $\partial_x u + \partial_y v + \partial_z w = 0,2 - 0,1 + 0,05 = 0,15\text{ s}^{-1}$.
3. Taxa de densidade no tanque: $d\rho/dt = (2,0 - 1,5)/5 = 0,100\text{ kg/(m}^3\text{s)}$.
A relação da tubulação usa escoamento incompressível; o cálculo do divergente mostra que o campo tridimensional tem expansão volumétrica não nula.

## Contraexemplo

Um gás em baixa velocidade pode frequentemente ser tratado como incompressível, mas um estudante que aplica $A_1v_1 = A_2v_2$ a um bocal supersônico com grande variação de densidade obtém a velocidade de saída errada. Em um bocal convergente-divergente, a densidade cai com a pressão e o que se conserva é $\rho A v$, não $Av$. O contraexemplo mostra que a relação incompressível para tubulações é um caso particular, não uma afirmação universal de continuidade. Da mesma forma, um campo de velocidade com divergente não nulo não pode descrever um líquido de densidade constante.

## Erro comum

Um erro frequente é escrever $\partial\rho/\partial t + \mathbf{u}\cdot\nabla\rho = 0$ e esquecer o termo $\rho\nabla\cdot\mathbf{u}$. Essa expressão é a derivada material sem o termo de expansão, de modo que enuncia incorretamente a continuidade compressível. Outro erro é elevar ao quadrado a razão de diâmetros em vez da razão de áreas, ou inverter a razão ao passar de uma seção larga para uma estreita, produzindo uma velocidade que diminui em vez de aumentar.

## Conceitos relacionados

Esta aula baseia-se no teorema do transporte de Reynolds e no divergente de um campo vetorial. Ela fornece a base para a equação do momento de Cauchy, as equações de Euler e a dinâmica de gases compressíveis.

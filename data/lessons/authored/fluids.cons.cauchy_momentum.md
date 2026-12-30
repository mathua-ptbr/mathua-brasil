# Equação do momento de Cauchy

A segunda lei de Newton aplicada a um volume material de um contínuo resulta na equação do momento de Cauchy, que equilibra a inércia com a tração superficial e a força de corpo. Escrita na forma diferencial, ela afirma que massa vezes aceleração é igual ao divergente do tensor de tensões mais a força de corpo por volume. É a origem comum das equações de Euler para escoamento invíscido, das equações de Navier-Stokes para fluidos newtonianos e das equações de Navier-Cauchy da elasticidade.

## Forma material do momento de Cauchy

Para um contínuo de densidade $\rho$, a equação do momento de Cauchy é
$$\rho\frac{D\mathbf{u}}{Dt} = \nabla\cdot\boldsymbol{\sigma} + \rho\mathbf{b}.$$
Em uma dimensão, com $\sigma_{xx} = -p$ e uma aceleração de corpo ao longo de x, isso se torna $\rho a = -dp/dx + \rho b_x$. Com densidade semelhante à da água $1000\text{ kg/m}^3$, aceleração de corpo $9,81\text{ m/s}^2$ e gradiente de pressão $5000\text{ Pa/m}$ favorecendo o movimento? Tomando $b = 9,81\text{ m/s}^2$ e $dp/dx = 5000\text{ Pa/m}$ opondo-se ao movimento, obtém-se $a = 9,81 - 5,00 = 4,81\text{ m/s}^2$. A mesma equação vale para qualquer tensão constitutiva, mantendo o divergente completo $\nabla\cdot\boldsymbol{\sigma}$.

## Balanço de momento em volume de controle

Integrando a equação do momento de Cauchy sobre um volume de controle, obtém-se o teorema do momento: a força resultante sobre o fluido é igual ao fluxo líquido de momento que sai menos o que entra, mais a acumulação. Para escoamento permanente incompressível através de um bocal com $\rho = 1000\text{ kg/m}^3$, $Q = 50\text{ L/s}$, velocidade de entrada $2\text{ m/s}$ e velocidade de saída $6\text{ m/s}$, a força axial sobre o fluido é
$$F = \dot m(v_2 - v_1) = 1000(0,050)(6 - 2) = 200\text{ N}.$$
Pela terceira lei de Newton, o fluido exerce $200\text{ N}$ sobre o bocal na direção oposta à da aceleração. Essa forma em volume de controle precisa apenas dos estados de entrada e saída, e não da distribuição interna de pressão.

## Aceleração por gradiente de pressão em um conduto

Em um conduto horizontal com forças viscosas e de corpo desprezíveis, a equação do momento de Cauchy se reduz a $\rho a = -dp/dx$. Para uma queda de pressão $\Delta p = 100\text{ kPa}$ ao longo de um comprimento $L = 10\text{ m}$ e densidade $\rho = 1000\text{ kg/m}^3$, a aceleração é
$$a = \frac{\Delta p}{\rho L} = \frac{100\times10^3}{1000\times 10} = 10,0\text{ m/s}^2.$$
O sinal é positivo na direção de pressão decrescente. Em um tubo viscoso real, uma força de cisalhamento na parede se opõe a essa força de pressão, de modo que a aceleração efetiva é menor e se anula no escoamento completamente desenvolvido, em que a queda de pressão equilibra o cisalhamento na parede.

## Definições e equações governantes

Seja $V(t)$ um volume material com fronteira $\partial V(t)$ e normal externa $\mathbf{n}$. A conservação do momento linear na forma integral é $d/dt\int_V \rho\mathbf{u}\,dV = \int_{\partial V}\boldsymbol{\sigma}\mathbf{n}\,dA + \int_V\rho\mathbf{b}\,dV$, em que $\boldsymbol{\sigma}$ é o tensor de tensões de Cauchy e $\mathbf{b}$ é a força de corpo por unidade de massa. Aplicando o teorema do transporte de Reynolds ao lado esquerdo e o teorema da divergência à tração superficial, obtém-se $\int_V[\partial_t(\rho\mathbf{u}) + \nabla\cdot(\rho\mathbf{u}\otimes\mathbf{u})]\,dV = \int_V[\nabla\cdot\boldsymbol{\sigma} + \rho\mathbf{b}]\,dV$. Expandindo o termo de fluxo e usando a continuidade de massa, a equação local se reduz a $\rho D\mathbf{u}/Dt = \nabla\cdot\boldsymbol{\sigma} + \rho\mathbf{b}$. Em componentes, $\rho(\partial_t u_i + u_j\partial_j u_i) = \partial_j\sigma_{ij} + \rho b_i$.

## Dedução

Comece com o balanço no volume material e use o transporte de Reynolds para levar a derivada do lado esquerdo para dentro de um volume de controle fixo. O termo de fluxo de momento é $\nabla\cdot(\rho\mathbf{u}\otimes\mathbf{u}) = \mathbf{u}\nabla\cdot(\rho\mathbf{u}) + \rho(\mathbf{u}\cdot\nabla)\mathbf{u}$. A equação da continuidade faz a primeira parte ser igual a $-\mathbf{u}\partial_t\rho$, de modo que a soma com $\partial_t(\rho\mathbf{u})$ resulta em $\rho(\partial_t\mathbf{u} + (\mathbf{u}\cdot\nabla)\mathbf{u}) = \rho D\mathbf{u}/Dt$. À direita, a integral da tração se torna $\int\nabla\cdot\boldsymbol{\sigma}\,dV$ componente a componente, via $\partial_j\sigma_{ij}$. Dividindo pelo volume arbitrário, obtém-se a equação diferencial do momento de Cauchy. Quando a tensão é a pressão isotrópica $\sigma_{ij} = -p\delta_{ij}$, seu divergente é $-\nabla p$. Para escoamento permanente em volume de controle, integrando ao longo de um tubo de corrente, obtém-se $\sum \dot m_{\mathrm{out}}\mathbf{u}_{\mathrm{out}} - \sum \dot m_{\mathrm{in}}\mathbf{u}_{\mathrm{in}} = \mathbf{F}$.

## Exemplo resolvido

Água de densidade $1000\text{ kg/m}^3$ escoa em regime permanente a $50\text{ L/s}$ através de um bocal que a acelera de $2\text{ m/s}$ para $6\text{ m/s}$. Determine a força sobre o fluido e sobre o bocal. Em seguida, determine a aceleração em um tubo horizontal com uma queda de pressão de $100\text{ kPa}$ ao longo de $10\text{ m}$.
1. Vazão mássica: $\dot m = \rho Q = 1000(0,050) = 50\text{ kg/s}$.
2. Variação de momento: $\dot m(v_2 - v_1) = 50(6 - 2) = 200\text{ N}$ sobre o fluido na direção do escoamento.
3. Reação: o fluido empurra o bocal com $200\text{ N}$ no sentido oposto ao do escoamento.
4. Aceleração por pressão: $a = \Delta p/(\rho L) = (100\times10^3)/(1000 \times 10) = 10,0\text{ m/s}^2$.
O resultado do bocal pressupõe escoamento permanente incompressível com força de corpo externa desprezível.

## Contraexemplo

Um estudante calcula a força sobre uma curva de tubulação multiplicando a queda de pressão pela área da seção transversal do tubo e ignorando o fluxo de momento. Para uma curva simétrica de $180^\circ$, o termo de pressão sozinho deixa de fora a grande variação de momento $\dot m(v_{\mathrm{out}} - v_{\mathrm{in}})$ na direção axial, e a força de pressão sobre a curva tem duas componentes simétricas que se somam à reação. Tanto a pressão quanto o fluxo de momento devem ser incluídos. Um segundo contraexemplo é usar $F = ma$ com a massa dentro do volume de controle para escoamento permanente; a massa de fluido no interior é constante, mas a força é não nula porque o momento flui através da fronteira.

## Erro comum

Esquecer a convenção de sinais da força de corpo e do gradiente de pressão é o erro mais comum: $-\nabla p$ aponta da pressão alta para a baixa, enquanto a gravidade aponta para baixo. Em problemas de volume de controle, usar vazão volumétrica em vez de vazão mássica omite a densidade, e esquecer que a força calculada sobre o fluido é oposta à força sobre a fronteira sólida inverte a resposta.

## Conceitos relacionados

Esta aula se apoia no tensor de tensões de Cauchy e em Momento linear e conservação. Ela fornece a base para as equações de Euler, as equações de Navier-Stokes e as equações de Navier-Cauchy da elastodinâmica.

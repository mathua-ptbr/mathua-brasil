# Potenciais de velocidade e escoamento de Laplace

O escoamento irrotacional em uma região simplesmente conexa admite um potencial escalar de velocidade cujo gradiente é o campo de velocidade. A incompressibilidade torna então o potencial harmônico, de modo que os problemas de escoamento potencial se reduzem a resolver a equação de Laplace com condições de contorno. A superposição de potenciais elementares, como escoamentos uniformes, fontes, sumidouros, dipolos e vórtices, produz padrões de escoamento ricos, incluindo o escoamento em torno de um cilindro. O escoamento potencial despreza a viscosidade e não consegue impor a condição de não deslizamento, mas prevê com precisão a pressão e a sustentação fora de camadas viscosas delgadas.

## Potencial de velocidade e equação de Laplace

Se $\mathbf{u} = \nabla\phi$ e o escoamento é incompressível, então $\nabla\cdot\mathbf{u} = \nabla^2\phi = 0$. Para um potencial plano $\phi = A(x^2 - y^2) + Bxy$ com $A = 2\text{ m/s}$ e $B = 3\text{ m/s}$ (unidades escolhidas de modo que os coeficientes tenham dimensão por metro), $u = \partial_x\phi = 2Ax + By$. Em $x = 1\text{ m}$ e $y = 2\text{ m}$, $u = 2(2)(1) + 3(2) = 10\text{ m/s}$. O potencial é harmônico porque os termos $x^2$ e $y^2$ se cancelam em $\nabla^2\phi$. O rotacional de $\nabla\phi$ é identicamente nulo, logo o escoamento é irrotacional.

## Superposição de escoamento uniforme e uma fonte pontual

O escoamento potencial é linear, então as velocidades provenientes de potenciais elementares se somam. Um escoamento uniforme $U$ ao longo de x mais uma fonte pontual de intensidade $m$ na origem tem potencial de velocidade $\phi = Ux + (m/(2\pi))\ln r$ e velocidade horizontal $u = U + (m/(2\pi))x/r^2$. Com $U = 10\text{ m/s}$, $m = 20\text{ m}^2/\text{s}$, $x = 2\text{ m}$ e $y = 1\text{ m}$, $r^2 = 5$, logo $u = 10 + 20(2)/(2\pi(5)) = 11{,}27\text{ m/s}$. A fonte injeta volume radialmente, e o escoamento combinado tem um ponto de estagnação a montante, onde a velocidade da fonte cancela o escoamento uniforme. A intensidade da fonte $m$ é igual ao fluxo de volume por unidade de profundidade através de um círculo em torno da origem.

## Escoamento em torno de um cilindro circular

Para um escoamento potencial uniforme de velocidade $U$ em torno de um cilindro circular de raio $R$ centrado na origem, as componentes radial e tangencial da velocidade fora do cilindro são
$$v_r = U\left(1 - \frac{R^2}{r^2}\right)\cos\theta,\qquad v_\theta = -U\left(1 + \frac{R^2}{r^2}\right)\sin\theta.$$
Na superfície $r = R$, $v_r = 0$ e $v_\theta = -2U\sin\theta$, de modo que a velocidade na superfície é o dobro da velocidade do escoamento livre no topo e na base e zero nos pontos de estagnação frontal e traseiro. Para $U = 10\text{ m/s}$, $R = 1\text{ m}$, $r = 2\text{ m}$ e $\theta = 30^\circ$, $v_r = 10(0{,}75)(0{,}866) = 6{,}495\text{ m/s}$ e $v_\theta = -10(1{,}25)(0{,}5) = -6{,}25\text{ m/s}$, resultando em velocidade $\sqrt{v_r^2+v_\theta^2} = 9{,}01\text{ m/s}$. O escoamento potencial tem arrasto resultante nulo sobre o cilindro, pelo paradoxo de d'Alembert, porque a pressão é simétrica à frente e atrás.

## Definições e equações governantes

O escoamento potencial exige um campo de velocidade irrotacional $\nabla\times\mathbf{u} = \mathbf{0}$ em um domínio simplesmente conexo e densidade constante para a incompressibilidade. A irrotacionalidade permite introduzir um potencial escalar de velocidade $\phi$ com $\mathbf{u} = \nabla\phi$; o rotacional de um gradiente é nulo. A continuidade $\nabla\cdot\mathbf{u} = 0$ fornece então a equação de Laplace $\nabla^2\phi = 0$. As condições de contorno para escoamento não viscoso são a de não penetração, $\mathbf{u}\cdot\mathbf{n} = \partial\phi/\partial n = U_n$, em superfícies sólidas, e a concordância no campo distante com o escoamento uniforme prescrito. Como a equação de Laplace é linear, os potenciais se superpõem. As soluções elementares incluem escoamento uniforme $\phi = Ux = Ur\cos\theta$, fonte ou sumidouro pontual $\phi = (m/(2\pi))\ln r$ com velocidade radial $v_r = m/(2\pi r)$, dipolo $\phi = \kappa\cos\theta/r$ e vórtice pontual $\phi = (\Gamma/(2\pi))\theta$ com $v_\theta = \Gamma/(2\pi r)$. Para o escoamento em torno de um cilindro, superpõem-se o escoamento uniforme $Ur\cos\theta$ e um dipolo $\kappa\cos\theta/r$ com $\kappa = UR^2$; a velocidade radial é $U(1 - R^2/r^2)\cos\theta$, que se anula em $r = R$. A velocidade tangencial decorre de $v_\theta = (1/r)\partial\phi/\partial\theta = -U(1 + R^2/r^2)\sin\theta$.

## Dedução

A partir de $\mathbf{u} = \nabla\phi$, calcule o divergente: $\nabla\cdot\mathbf{u} = \partial_i\partial_i\phi = \nabla^2\phi$. Igualá-lo a zero prova a equação de Laplace. Reciprocamente, tome o rotacional: $\nabla\times\nabla\phi = 0$ identicamente, provando a irrotacionalidade. Para o cilindro, comece com $\phi = Ur\cos\theta(1 + R^2/r^2)$. Em coordenadas polares, $v_r = \partial\phi/\partial r = U\cos\theta(1 - R^2/r^2)$ e $v_\theta = (1/r)\partial\phi/\partial\theta = -U\sin\theta(1 + R^2/r^2)$. Em $r = R$, $v_r = 0$, logo o contorno do cilindro é uma linha de corrente e nenhum fluido atravessa o sólido. Bernoulli ao longo de uma linha de corrente na superfície fornece $p = p_\infty + \frac{1}{2}\rho U^2(1 - 4\sin^2\theta)$, que é simétrica sob $\theta \to \pi - \theta$, de modo que as pressões frontal e traseira se cancelam e o arrasto é nulo. A viscosidade quebra essa simetria no escoamento real e cria uma esteira e arrasto.

## Exemplo resolvido

Um potencial plano é $\phi = 2(x^2-y^2) + 3xy$ com unidades dispostas de modo que as velocidades estejam em m/s. Encontre $u$ em $(1,2)\text{ m}$. Um escoamento uniforme $U = 10\text{ m/s}$ é superposto a uma fonte $m = 20\text{ m}^2/\text{s}$; encontre $u$ em $(2,1)\text{ m}$. Para o escoamento em torno de um cilindro com $U = 10\text{ m/s}$, $R = 1\text{ m}$, encontre a velocidade em $r = 2\text{ m}$, $\theta = 30^\circ$.
1. Derivada do potencial: $u = \partial_x\phi = 2Ax + By = 2(2)(1) + 3(2) = 10\text{ m/s}$.
2. Superposição da fonte: $r^2 = 5$, logo $u = 10 + (20)(2)/(2\pi(5)) = 11{,}27\text{ m/s}$.
3. Componentes no cilindro: $v_r = 10(1-1/4)(0{,}866) = 6{,}495\text{ m/s}$, $v_\theta = -10(1+1/4)(0{,}5) = -6{,}25\text{ m/s}$.
4. Velocidade: $\sqrt{6{,}495^2 + 6{,}25^2} = 9{,}01\text{ m/s}$.
A velocidade no cilindro excede a do escoamento livre porque o escoamento acelera em torno dos ombros do obstáculo.

## Contraexemplo

Um estudante resolve a equação de Laplace para o escoamento em torno de um cilindro e então impõe a condição de não deslizamento $v_\theta = 0$ na superfície, além da condição de não penetração. Nenhum escoamento potencial não nulo pode satisfazer ambas, e com a velocidade tangencial forçada a zero a solução colapsa para o repouso. Na realidade, a viscosidade cria uma camada limite delgada onde a velocidade cai do valor externo do escoamento potencial até zero na parede; a solução potencial externa usa apenas a condição de não penetração. Impor a condição de não deslizamento a uma solução potencial não viscosa é um erro de categoria. Por outro lado, usar o escoamento potencial para prever o arrasto em um corpo rombudo fornece o resultado de arrasto nulo de d'Alembert, contradito pelo arrasto de forma medido, decorrente da separação.

## Erro comum

Usar $\nabla\phi$ com o sinal errado ou tomar $v = -\nabla\phi$ sem declarar a convenção inverte todas as direções de velocidade. Confundir um potencial de fonte $(m/2\pi)\ln r$ com um potencial de vórtice $(\Gamma/2\pi)\theta$ troca a entrada radial por turbilhonamento. Em coordenadas polares, esquecer o fator $1/r$ em $v_\theta = (1/r)\partial\phi/\partial\theta$ torna as velocidades tangenciais erradas por um fator igual ao raio. Por fim, um potencial existe apenas em um domínio irrotacional simplesmente conexo; um potencial de ângulo multivalorado para um vórtice descreve circulação não nula em torno da origem excluída, mesmo que o escoamento seja irrotacional ali.

## Conceitos relacionados

Esta aula se baseia no teorema da circulação de Kelvin, na vorticidade de Helmholtz e na equação de Laplace. Ela fornece a base para potenciais complexos, a sustentação de Kutta-Joukowski e os métodos de painéis e de elementos de contorno.

# Campo de vorticidade e escoamento irrotacional

A vorticidade é o rotacional do campo de velocidades, $\boldsymbol{\omega} = \nabla\times\mathbf{u}$. Ela mede o dobro da velocidade angular local de um elemento de fluido e é não nula apenas onde o campo de velocidades tem circulação em torno de laços infinitesimais. Um escoamento com $\boldsymbol{\omega} = \mathbf{0}$ é irrotacional e admite um potencial de velocidades quando o domínio é simplesmente conexo. A vorticidade é transportada por advecção, esticada por gradientes de velocidade e difundida pela viscosidade.

## Vorticidade de um campo de velocidades plano

No plano xy, a vorticidade tem apenas a componente z $\omega_z = \partial v/\partial x - \partial u/\partial y$. Para o campo linear $u = 2x + 0.5y$ e $v = -0.3x + y$, $\partial u/\partial y = 0.5$ e $\partial v/\partial x = -0.3$, logo $\omega_z = -0.3 - 0.5 = -0.8\text{ s}^{-1}$. O sinal negativo significa rotação no sentido horário dos elementos de fluido. A vorticidade é um campo vetorial; em três dimensões, todas as três componentes do rotacional são necessárias para caracterizar a rotação.

## Vorticidade em coordenadas polares

Para um escoamento axisimétrico $\mathbf{u} = v_\theta(r)\hat{\mathbf{e}}_\theta$, a única componente da vorticidade é
$$\omega_z = \frac{1}{r}\frac{d(r v_\theta)}{dr}.$$
Para $v_\theta = 0.5r^2 + 0.2r$ com $r$ em m e $v_\theta$ em m/s, $r v_\theta = 0.5r^3 + 0.2r^2$, logo $\omega_z = 3(0.5)r + 2(0.2) = 1.5r + 0.4$. Em $r = 2\text{ m}$, $\omega_z = 3.40\text{ s}^{-1}$. Um vórtice livre $v_\theta = \Gamma/(2\pi r)$ tem $r v_\theta$ constante e, portanto, vorticidade nula em todos os pontos, exceto na origem singular.

## Vorticidade de um campo tridimensional

Em três dimensões, $\boldsymbol{\omega} = (\partial w/\partial y - \partial v/\partial z,\, \partial u/\partial z - \partial w/\partial x,\, \partial v/\partial x - \partial u/\partial y)$. Para $\mathbf{u} = (ay, bz, cx)$ com $a = 1$, $b = 2$ e $c = 3$, o rotacional é $(-b, -c, -a) = (-2, -3, -1)\text{ s}^{-1}$, com módulo $\sqrt{4+9+1} = 3.742\text{ s}^{-1}$. Todas as três componentes aparecem, embora cada componente da velocidade dependa de apenas uma coordenada perpendicular.

## Definições e equações governantes

Seja $\mathbf{u}(\mathbf{x},t)$ um campo de velocidades diferenciável. A vorticidade é $\boldsymbol{\omega} = \nabla\times\mathbf{u}$. Em componentes cartesianas, $\omega_x = \partial_y u_z - \partial_z u_y$, $\omega_y = \partial_z u_x - \partial_x u_z$ e $\omega_z = \partial_x u_y - \partial_y u_x$. Ela é igual ao dobro do vetor axial do tensor de spin: $\boldsymbol{\omega} = 2\boldsymbol{\omega}_{\mathrm{spin}}$. Escoamento irrotacional significa $\nabla\times\mathbf{u} = \mathbf{0}$; em um domínio simplesmente conexo, isso é equivalente à existência de um potencial de velocidades unívoco $\phi$ com $\mathbf{u} = \nabla\phi$, pois um campo gradiente tem rotacional nulo e, reciprocamente, um campo com rotacional nulo em uma região simplesmente conexa tem integrais de linha independentes do caminho. Em coordenadas polares, a vorticidade axial de um campo de velocidade azimutal se reduz a $\omega_z = (1/r)\,d(r v_\theta)/dr$.

## Dedução

Em coordenadas cartesianas, o rotacional é o determinante da matriz formal
$$\nabla\times\mathbf{u} = \begin{vmatrix}\hat{\mathbf{e}}_x & \hat{\mathbf{e}}_y & \hat{\mathbf{e}}_z\\ \partial_x & \partial_y & \partial_z\\ u_x & u_y & u_z\end{vmatrix}.$$
Expandindo ao longo da primeira linha, obtêm-se as três componentes listadas acima. Em coordenadas polares, as componentes radial e tangencial da velocidade são $v_r = (1/r)\partial\psi/\partial\theta$ e $v_\theta = -\partial\psi/\partial r$ para uma função corrente; para um escoamento puramente azimutal, apenas $v_\theta$ sobrevive e o rotacional se reduz a $(1/r)d(r v_\theta)/dr$. Para $v_\theta = c/r$, $r v_\theta = c$ é constante, então o rotacional se anula para $r > 0$, o que corresponde ao vórtice potencial. Integrando $r v_\theta$ ao longo de um laço que envolve a origem, obtém-se $\Gamma = 2\pi c$, de modo que a circulação reside no ponto singular, enquanto o campo ao redor é irrotacional.

## Exemplo resolvido

Um escoamento plano tem componentes de velocidade $u = 2x + 0.5y$ e $v = -0.3x + y$ em m/s. Calcule sua vorticidade e verifique se ele é irrotacional. Em seguida, calcule a vorticidade axial de $v_\theta = 0.5r^2 + 0.2r$ em $r = 2\text{ m}$.
1. Derivadas parciais: $\partial u/\partial y = 0.5\text{ s}^{-1}$ e $\partial v/\partial x = -0.3\text{ s}^{-1}$.
2. Vorticidade: $\omega_z = -0.3 - 0.5 = -0.8\text{ s}^{-1}$; o escoamento é rotacional e os elementos giram no sentido horário.
3. Escoamento azimutal em polares: $\omega_z = 1.5r + 0.4 = 3.0 + 0.4 = 3.4\text{ s}^{-1}$ em $r = 2\text{ m}$.
Um rotacional não nulo no primeiro campo mostra diretamente por que ele não pode ser escrito como $\nabla\phi$ com um potencial unívoco.

## Contraexemplo

O vórtice livre $u_x = -\Gamma y/(2\pi r^2)$, $u_y = \Gamma x/(2\pi r^2)$ tem rotacional nulo em todos os pontos com $r > 0$, mas sua circulação ao longo de um círculo que envolve a origem é $\Gamma \ne 0$. Isso parece contradizer a afirmação de que rotacional nulo implica potencial e circulação nula. A resolução é que o domínio exclui a origem e não é simplesmente conexo; a circulação é carregada pelo núcleo singular do vórtice. Ignorar a topologia do domínio ao invocar o teorema do escoamento potencial é o contraexemplo.

## Erro comum

Confundir vorticidade com velocidade angular é comum. A rotação de corpo rígido $\mathbf{u} = (-\Omega y, \Omega x)$ tem vorticidade $2\Omega$, o dobro da velocidade angular, porque a vorticidade é o rotacional e não o spin. Outro erro é inferir irrotacionalidade a partir de linhas de corrente retas ou de escoamento paralelo com gradiente de cisalhamento: o cisalhamento simples $u = \gamma y$ tem linhas de corrente retas, mas vorticidade constante não nula $-\gamma$.

## Conceitos relacionados

Esta aula se baseia em Gradiente de velocidade, taxa de deformação e tensor de spin e em Rotacional de um campo vetorial. Ela fornece a base para Circulação e teorema de Stokes e para o teorema da circulação de Kelvin.

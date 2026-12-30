# Equações de Navier-Cauchy da elastodinâmica

Combinando o momento de Cauchy com a lei constitutiva elástica linear isotrópica, obtêm-se as equações de Navier-Cauchy da elastodinâmica: uma equação de onda vetorial para o deslocamento com duas constantes elásticas e a densidade. No equilíbrio estático, ela relaciona os gradientes de deslocamento às forças de corpo e, para campos de deslocamento puros, determina a força de corpo ou o estado de tensão necessários. As equações se reduzem a equações de onda escalares para ondas elásticas longitudinais e transversais em meios ilimitados.

## Força de corpo de Navier-Cauchy para um campo de deslocamento quadrático

A equação elastodinâmica de Navier-Cauchy é
$$\rho\frac{\partial^2\mathbf{u}}{\partial t^2} = (\lambda+\mu)\nabla(\nabla\cdot\mathbf{u}) + \mu\nabla^2\mathbf{u} + \mathbf{f}.$$
No equilíbrio estático com deslocamento $u_x = ax^2$ e $u_y = by^2$, $\nabla\cdot\mathbf{u} = 2ax + 2by$, $\nabla(\nabla\cdot\mathbf{u}) = (2a,2b)$ e $\nabla^2\mathbf{u} = (2a,2b)$. A força de corpo necessária por volume é $\mathbf{f} = -2(\lambda+\mu)(a,b) - 2\mu(a,b) = -2(\lambda+2\mu)(a,b)$. Com $\lambda = 100\text{ GPa}$, $\mu = 80\text{ GPa}$, $a = 0.1\text{ m}^{-1}$ e $b = 0.2\text{ m}^{-1}$, seu módulo é $116.28\text{ GN/m}^3$.

## Equilíbrio estático para um deslocamento polinomial misto

Aplicando o mesmo operador a $u_x = axy$ e $u_y = bx^2$, obtém-se $\nabla\cdot\mathbf{u} = ay$, $\nabla(\nabla\cdot\mathbf{u}) = (0,a)$ e $\nabla^2\mathbf{u} = (0,2b)$. A componente x da resultante elastostática é zero e a componente y da força de corpo necessária é
$$f_y = -[(\lambda+\mu)a + 2\mu b].$$
Com $\lambda = 100\text{ GPa}$, $\mu = 80\text{ GPa}$, $a = 0.1\text{ m}^{-1}$ e $b = 0.2\text{ m}^{-1}$, $f_y = -(180\times0.1 + 160\times0.2) = -50.00\text{ GN/m}^3$. Um valor negativo significa que a força de corpo aponta no sentido oposto ao da direção y positiva para a forma de deslocamento prescrita.

## Tensão uniaxial restringida a partir de Navier-Cauchy

Quando a deformação lateral é suprimida, a tensão axial é $\sigma = (\lambda+2\mu)\varepsilon$. Para $\lambda = 100\text{ GPa}$, $\mu = 80\text{ GPa}$ e deformação axial $\varepsilon = 0.001$, a combinação de Lamé é $\lambda+2\mu = 260\text{ GPa}$ e
$$\sigma = (260\times10^9)(0.001) = 260\text{ MPa}.$$
Isso é maior que a tensão uniaxial não restringida $E\varepsilon$, porque a expansão lateral é impedida e o material é efetivamente mais rígido em deformação unidimensional. O mesmo módulo $\lambda+2\mu$ governa a velocidade da onda P longitudinal e é chamado de módulo da onda P ou módulo longitudinal.

## Definições e equações governantes

Seja $\mathbf{u}(\mathbf{x},t)$ o campo de deslocamento de um sólido elástico linear isotrópico homogêneo com densidade $\rho$, parâmetros de Lamé $\lambda$ e $\mu$, e força de corpo por volume $\mathbf{f}$. O momento de Cauchy dá $\rho\partial^2\mathbf{u}/\partial t^2 = \nabla\cdot\boldsymbol{\sigma} + \mathbf{f}$. Substituindo a lei isotrópica $\sigma_{ij} = \lambda\varepsilon_{kk}\delta_{ij} + 2\mu\varepsilon_{ij}$ com $\varepsilon_{ij} = \frac{1}{2}(\partial_i u_j + \partial_j u_i)$, obtém-se a equação de Navier-Cauchy $\rho\mathbf{u}_{tt} = (\lambda+\mu)\nabla(\nabla\cdot\mathbf{u}) + \mu\nabla^2\mathbf{u} + \mathbf{f}$. No equilíbrio estático, o lado esquerdo é zero e $\mathbf{f}$ deve equilibrar o operador elástico. Em componentes, $f_i = -(\lambda+\mu)\partial_i\partial_k u_k - \mu\partial_k\partial_k u_i$. Um campo de deslocamento é admissível se $\mathbf{f}$ for interpretado como a força de corpo distribuída necessária para mantê-lo. Para força de corpo nula, a equação de equilíbrio $(\lambda+\mu)\nabla(\nabla\cdot\mathbf{u}) + \mu\nabla^2\mathbf{u} = 0$ é a equação estática de Navier usada para problemas de valor de contorno em elasticidade.

## Dedução

Calcule o divergente $\nabla\cdot\mathbf{u} = \partial_x u_x + \partial_y u_y + \partial_z u_z$ e, em seguida, seu gradiente. O laplaciano vetorial é a soma componente a componente das segundas derivadas parciais, então, para componentes polinomiais, cada termo é diferenciado duas vezes. Para $u_x = ax^2$ e $u_y = by^2$, $\partial_x^2 u_x = 2a$, $\partial_y^2 u_x = 0$ e a componente y dá, de modo análogo, $2b$; o gradiente do divergente é $(2a,2b)$ e o laplaciano é $(2a,2b)$. Combinando, obtém-se $\mathbf{f} = -[(\lambda+\mu) + \mu](2a,2b) = -2(\lambda+2\mu)(a,b)$. Para $u_x = axy$, $u_y = bx^2$, o divergente é $ay$, seu gradiente é $(0,a)$ e o laplaciano vetorial é $(0,2b)$, porque $u_x$ é linear em y e $u_y$ tem apenas uma segunda derivada em $x^2$. A resultante elástica em x é zero e a componente y dá o $f_y$ indicado. Na deformação uniaxial, apenas $\varepsilon_{11} \ne 0$, então $\sigma_{11} = \lambda\varepsilon_{11} + 2\mu\varepsilon_{11} = (\lambda+2\mu)\varepsilon_{11}$.

## Exemplo resolvido

Um sólido tem $\lambda = 100\text{ GPa}$ e $\mu = 80\text{ GPa}$. Encontre o módulo da força de corpo para $u_x = 0.1x^2$ e $u_y = 0.2y^2$, a força de corpo em y para $u_x = 0.1xy$ e $u_y = 0.2x^2$, e a tensão axial na deformação uniaxial 0.001.
1. Campo quadrático: $f = 2(100+160)\sqrt{0.1^2+0.2^2} = 520(0.2236) = 116.27\text{ GN/m}^3$.
2. Campo misto: $f_y = -[(100+80)(0.1) + 2(80)(0.2)] = -(18 + 32) = -50.00\text{ GN/m}^3$.
3. Tensão em deformação uniaxial: $\sigma = (100+160)\times10^9 \times 0.001 = 260\text{ MPa}$.
Todos os módulos foram convertidos de GPa para Pa antes de serem combinados com deformações ou gradientes em metros inversos.

## Contraexemplo

Um estudante supõe que um campo de deslocamento com força de corpo nula deve satisfazer $\nabla^2\mathbf{u} = 0$ em cada componente. Para o campo $u_x = ax^2$, $u_y = 0$, o laplaciano vetorial é $(2a,0)$ e o gradiente do divergente também é $(2a,0)$, então o termo elástico de Navier-Cauchy é $2a(\lambda+2\mu)$ em vez de zero. O campo não é um estado de equilíbrio sem uma força de corpo distribuída. Uma componente de deslocamento harmônica não é suficiente, porque o termo do divergente acopla as componentes, a menos que o material seja incompressível ou o deslocamento tenha divergente nulo.

## Erro comum

Usar $\rho$ em g/cm³ ou módulos em GPa sem unidades consistentes produz forças de corpo erradas por muitas ordens de magnitude. Outro erro comum é descartar o termo $(\lambda+\mu)\nabla(\nabla\cdot\mathbf{u})$ e tratar cada componente do deslocamento como uma equação de onda escalar independente; isso ignora o acoplamento longitudinal e fornece velocidades de onda incorretas. Por fim, escrever o operador elástico com $\mu$ onde deveria estar $\lambda$ troca a rigidez de cisalhamento pela de compressão.

## Conceitos relacionados

Esta aula se baseia nos parâmetros de Lamé, no módulo de Young e no coeficiente de Poisson e na equação do momento de Cauchy. Ela fornece a base para a propagação de ondas elásticas, a compatibilidade de Saint-Venant e a elastodinâmica numérica.

# Classe de Euler e Gauss-Bonnet

A classe de Euler é a classe característica de topo de um fibrado vetorial real orientado. Ela obstrui seções que não se anulam em nenhum ponto e, para o fibrado tangente, integra-se à característica de Euler.

## Definição

Seja $E\to M$ um fibrado vetorial real orientado de posto par $r=2k$ sobre uma variedade fechada orientada $n$-dimensional, com classe de Euler $e(E)\in H^r(M;\mathbb Z)$. Ela pode ser definida por meio do pfaffiano da forma de curvatura de uma conexão métrica orientada ou como a obstrução primária a uma seção que não se anula em nenhum ponto. Para o fibrado tangente de uma variedade riemanniana fechada orientada de dimensão par, o teorema de Gauss-Bonnet-Chern identifica
$$e(TM)=\left[\frac{1}{(2\pi)^k}\operatorname{Pf}(\Omega)\right]\in H^r(M;\mathbb R)$$
com a classe de Chern de topo do fibrado tangente complexificado no caso complexo. Para um fibrado real orientado de posto ímpar, a classe de Euler é de dois torção e se anula racionalmente, pois inverter a orientação das fibras muda seu sinal.

## Teorema e demonstração

**Teorema.** A classe de Euler satisfaz a naturalidade $f^*e(E)=e(f^*E)$, a fórmula do produto de Whitney $e(E\oplus F)=e(E)\cup e(F)$ quando ambos os fibrados são orientados e os postos se somam adequadamente, e $e(E)=0$ se $E$ admite uma seção que não se anula em nenhum ponto. Para uma superfície fechada orientada de gênero $g$,
$$\int_\Sigma e(T\Sigma)=\chi(\Sigma)=2-2g.$$
De modo mais geral, para uma variedade fechada orientada $M$ de dimensão par, $\int_M e(TM)=\chi(M)$. Para uma superfície fechada não orientável, a classe de Euler integral usual é substituída por coeficientes torcidos ou por uma classe de Stiefel-Whitney $w_2$ módulo 2.

**Esboço da demonstração.** Sobre o fibrado de esferas $S(E)$ de um fibrado orientado de posto $r$, o pullback da classe de Euler é a obstrução a uma seção do fibrado de esferas; pela teoria da obstrução, a obstrução primária está em $H^r(M;\mathbb Z)$, e uma seção globalmente não nula trivializa o fibrado de esferas, de modo que a classe se anula. Para uma soma de Whitney de fibrados orientados, a construção do fibrado de esferas fatora-se pela junção, dando a multiplicatividade da classe de Euler. Demonstração de Chern-Weil do teorema de Gauss-Bonnet: para uma variedade riemanniana fechada orientada de dimensão par, o pfaffiano da matriz de curvatura da conexão de Levi-Civita é uma $r$-forma fechada cuja classe de de Rham é $e(TM)$; sua integral é igual à característica de Euler pelo teorema de Gauss-Bonnet-Chern, demonstrado integrando localmente sobre uma triangulação com o uso da fórmula de Gauss-Bonnet em simplices geodésicos. Em dimensão dois, o pfaffiano reduz-se a $K\,dA$, recuperando o teorema clássico de Gauss-Bonnet.

## Exemplo resolvido

Para uma superfície fechada orientável de gênero $g=2$, a característica de Euler é
$$\chi=2-2g=2-4=-2,$$
logo $\int_\Sigma e(T\Sigma)=-2$. Para $g=3$ o valor é $2-6=-4$, e para a esfera $g=0$ é 2. Para uma superfície orientável compacta de gênero 1 com 2 componentes de fronteira, a característica de Euler é $2-2\cdot1-2=-2$, e o número de Euler do fibrado tangente relativo à fronteira fornece o mesmo valor.

## Contraexemplo

Em uma superfície não orientável, como o plano projetivo real $\mathbb{RP}^2$, não existe classe de Euler integral do fibrado tangente com coeficientes inteiros usuais, pois o fibrado tangente não é orientável; usa-se a classe de Euler torcida ou $w_2$. Além disso, a classe de Euler de um fibrado real orientado de posto ímpar se anula racionalmente: a inversão de orientação muda seu sinal, e a dimensão da fibra é ímpar, de modo que a classe racional deve ser nula.

## Erros comuns

A classe de Euler não está definida para fibrados reais não orientáveis sem coeficientes torcidos e, para fibrados reais de posto ímpar, ela se anula racionalmente. Além disso, o anulamento da classe de Euler é necessário, mas não suficiente em geral, para a existência de uma seção que não se anula em nenhum ponto quando o posto é menor que a dimensão da base; a teoria da obstrução tem obstruções de ordem superior em geral, embora, no caso de posto máximo sobre uma variedade fechada orientada, a classe de Euler seja a obstrução primária.

## Conceitos relacionados

Baseia-se em classes características, Gauss-Bonnet e classes de Chern. Conduz a Poincaré-Hopf, teoria do índice e ao teorema de Gauss-Bonnet-Chern em dimensões superiores.

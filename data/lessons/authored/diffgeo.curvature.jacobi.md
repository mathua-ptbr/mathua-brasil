# Campos de Jacobi

Os campos de Jacobi são variações infinitesimais de geodésicas. Eles satisfazem uma equação linear de segunda ordem governada pela curvatura e determinam os pontos conjugados e a focalização local das geodésicas.

## Definição

Seja $\gamma$ uma geodésica em uma variedade riemanniana e seja $F(t,s)$ uma variação suave de $\gamma$ por geodésicas com $F(t,0)=\gamma(t)$. O campo de variação $J(t)=\partial_sF(t,0)\big|_{s=0}$ é um campo de Jacobi ao longo de $\gamma$ e satisfaz a equação de Jacobi
$$J''+R(J,\gamma')\gamma'=0,$$
onde $J''$ é a derivada covariante ao longo de $\gamma$. Um campo de Jacobi é determinado pelos dados iniciais $J(0)$ e $J'(0)$. Dois pontos $\gamma(0)$ e $\gamma(t_0)$ são conjugados ao longo de $\gamma$ se existe um campo de Jacobi não nulo ao longo de $\gamma$ com $J(0)=0=J(t_0)$. A multiplicidade é a dimensão do espaço de tais campos de Jacobi.

## Teorema e demonstração

**Teorema.** O espaço de campos de Jacobi ao longo de uma geodésica em uma variedade de dimensão $n$ tem dimensão $2n$. O subespaço dos campos de Jacobi que se anulam em $t=0$ tem dimensão $n$ e corresponde a variações por geodésicas que partem de $\gamma(0)$. No espaço euclidiano plano $R(J,\gamma')\gamma'=0$, de modo que os campos de Jacobi são $J(t)=A+tB$. Em uma esfera de raio $R$, o primeiro ponto conjugado ao longo de uma geodésica de velocidade unitária ocorre à distância $\pi R$ com multiplicidade $n-1$.

**Esboço da demonstração.** A equação de Jacobi é um sistema linear de EDO de segunda ordem para as componentes de $J$ em um referencial paralelo ao longo de $\gamma$. Os coeficientes são suaves porque o tensor de curvatura é suave. A existência e a unicidade para cada par inicial $(J(0),J'(0))$ fornecem um espaço de soluções de dimensão $2n$. Se $J(0)=0$, o parâmetro $J'(0)$ sozinho determina $J$, o que dá dimensão $n$. No espaço plano o termo de curvatura se anula e a integração de $J''=0$ fornece campos lineares. Na esfera de raio $R$, a curvatura é $K=1/R^2$, de modo que, em um referencial normal paralelo, a equação é $J''+(1/R^2)J=0$; as soluções que se anulam em 0 são múltiplos de $\sin(t/R)$, que se anula pela primeira vez em $t=\pi R$ em cada uma das $n-1$ direções normais, dando multiplicidade $n-1$.

## Exemplo resolvido

No espaço euclidiano plano, seja $J(t)=A+tB$. Se em uma coordenada $A=3$ e $B=4$, então em $t=2$ essa coordenada é $J(2)=3+2\cdot4=11$. Em $S^2$, um campo de Jacobi normal ao longo de uma geodésica tem a forma $J(t)=A\cos t+B\sin t$. Com $A=5$ e $B=-2$, em $t=\pi/2$ obtemos $J(\pi/2)=B=-2$.

## Contraexemplo

Em um plano plano, o campo de Jacobi não nulo $J(t)=t\,e_1$ se anula apenas em $t=0$, de modo que não há pontos conjugados e todo campo de Jacobi que se anula no início permanece não nulo para $t>0$. Na esfera unitária, o campo de Jacobi $J(t)=\sin t\,e_2$ se anula em $t=\pi$, mostrando que campos de Jacobi não nulos podem se anular novamente e que as geodésicas deixam de ser localmente minimizantes nos pontos conjugados.

## Erros comuns

A equação escalar $J''+KJ=0$ é válida apenas em dimensão dois ou para curvatura seccional constante em um referencial paralelo adequado; em dimensões superiores o operador de curvatura atua sobre o campo de Jacobi vetorial. Além disso, um ponto conjugado nem sempre é o ponto de corte: o ponto de corte pode ocorrer antes do primeiro ponto conjugado em algumas direções.

## Conceitos relacionados

Baseia-se em geodésicas e no tensor de curvatura. Conduz aos teoremas de comparação, ao teorema de Bonnet-Myers e a argumentos com a forma do índice.

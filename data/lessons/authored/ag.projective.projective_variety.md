# Variedades projetivas

Uma variedade projetiva é um subconjunto fechado irredutível do espaço projetivo. Diferentemente de uma variedade afim, ela não tem pontos faltantes no infinito, de modo que curvas e superfícies projetivas gozam de fortes propriedades de finitude, como o teorema de Bézout e a completude. Seu anel de coordenadas homogêneo carrega uma dimensão a mais do que a variedade porque também registra a direção de escala por meio do cone afim sobre a variedade.

## Definições e hipóteses

Seja $k$ um corpo algebricamente fechado e seja $I\subset S=k[x_0,\dots,x_n]$ um ideal homogêneo, radical e saturado com $V_h(I)\neq\emptyset$ e $S/I$ um domínio. A variedade projetiva associada a $I$ é
$$X=V_h(I)=\{[x]\in\mathbb{P}^n_k:F(x)=0\text{ para todo }F\text{ homogêneo em }I\},$$
com a topologia de Zariski cujos conjuntos fechados são interseções com conjuntos de zeros de ideais homogêneos.

**Definição.** O anel de coordenadas homogêneo de $X$ é $S(X)=S/I(X)$, onde $I(X)$ é o ideal homogêneo de todos os polinômios homogêneos que se anulam em $X$. A dimensão de $X$ é o comprimento máximo $d$ de uma cadeia de subconjuntos fechados irredutíveis não vazios $X_0\subsetneq X_1\subsetneq\dots\subsetneq X_d=X$. Equivalentemente, $\dim X=\dim S(X)-1$ pelo teorema do ideal principal para o cone afim.

## Teorema e demonstração

**Teorema.** Seja $X\subset\mathbb{P}^n_k$ uma variedade projetiva definida por um ideal homogêneo $I$ de altura $c$. Então toda componente prima minimal de $X$ tem dimensão $n-c$, e o anel de coordenadas $S(X)$ é um domínio graduado finitamente gerado cujas partes graduadas têm dimensão finita. Se $X$ é irredutível e definida por $r$ equações que formam uma sequência regular de graus homogêneos $d_1,\dots,d_r$, então $\dim X=n-r$ e o coeficiente líder do polinômio de Hilbert é proporcional ao produto dos graus.

**Esboço da demonstração.** O cone afim $C(X)=\{x\in k^{n+1}:F(x)=0\text{ para todo }F\in I\}$ tem anel de coordenadas $S(X)$ e é um domínio quando $S(X)$ é um domínio. Sua dimensão de Krull é igual a $\dim S(X)$, e a projetivização remove a direção de escala unidimensional, o que diminui a dimensão em uma unidade. Logo $\dim X=\dim C(X)-1$. Para uma interseção completa de $r$ equações homogêneas em $n+1$ variáveis afins, o teorema da altura de Krull fornece $\dim C(X)=n+1-r$, de modo que $\dim X=n-r$. A afirmação sobre o grau decorre do termo líder da série de Hilbert $\prod_{i=1}^r(1-t^{d_i})/(1-t)^{n+1}$. Essa dedução explica o deslocamento exato de dimensão entre os cones projetivo e afim.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** A reta projetiva $\mathbb{P}^1_k\subset\mathbb{P}^1_k$ é definida pelo ideal nulo e tem dimensão 1. Um único ponto $P=[1:0:1]\in\mathbb{P}^2_k$ é a variedade projetiva definida pelas duas formas lineares homogêneas independentes $x_1=0$ e $x_0-x_2=0$, cujo lugar de zeros comum tem dimensão $2-2=0$. Em coordenadas homogêneas, o ponto satisfaz $x_1=0$ e $x_0=x_2$, de modo que todo representante é um múltiplo não nulo de $(1,0,1)$.

**Contraexemplo.** A reta afim $\mathbb{A}^1_k$ não é uma variedade projetiva no sentido ingênuo de ser um subconjunto fechado de algum $\mathbb{P}^n$ isomorfo a $\mathbb{A}^1$. Qualquer subconjunto fechado de $\mathbb{P}^1$ é finito ou é todo o $\mathbb{P}^1$, pois todo polinômio homogêneo não nulo em duas variáveis tem apenas um número finito de raízes projetivas. O ponto faltante no infinito não pode ser restaurado dentro de $\mathbb{P}^1$, de modo que $\mathbb{A}^1$ não é completa da mesma forma que uma variedade projetiva.

**Erro comum.** Os estudantes frequentemente afirmam que a dimensão de uma curva projetiva definida por uma equação homogênea em $\mathbb{P}^2$ é 2 porque o anel de coordenadas tem três variáveis antes de impor uma relação. O cone afim tem dimensão $3-1=2$, mas a curva projetiva tem dimensão 1 após a projetivização. Subtraia sempre uma unidade da dimensão do cone afim, de modo que uma curva plana em $\mathbb{P}^2$ é unidimensional.

## Conceitos relacionados

Esta aula se baseia em espaço projetivo, ideais homogêneos e dimensão afim. Ela conduz ao teorema de Bézout, a curvas e seu gênero e a mergulhos projetivos como as aplicações de Segre e de Veronese.

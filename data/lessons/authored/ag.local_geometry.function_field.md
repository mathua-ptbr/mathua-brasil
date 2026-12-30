# Corpos de funções de variedades

O corpo de funções de uma variedade irredutível é o corpo das funções racionais sobre ela. Ele esquece o anel de coordenadas detalhado, mas lembra a classe de equivalência birracional da variedade. Seu grau de transcendência sobre o corpo de base é igual à dimensão da variedade, de modo que a dimensão pode ser medida pela teoria dos corpos e as aplicações racionais entre variedades tornam-se homomorfismos de corpos na direção oposta.

## Definições e hipóteses

Seja $k$ um corpo e seja $X$ uma variedade afim irredutível sobre $k$ com anel de coordenadas $k[X]$, que é um domínio. O corpo de funções de $X$ é a localização
$$k(X)=\operatorname{Frac}(k[X])=\left\{\frac{f}{g}:f,g\in k[X],\ g\neq0\right\}.$$
Os elementos são funções racionais sobre $X$, definidas em algum subconjunto aberto não vazio onde o denominador não se anula.

**Definição.** O grau de transcendência $\operatorname{trdeg}_k k(X)$ é o número máximo de elementos algebricamente independentes de $k(X)$ sobre $k$. Para uma variedade irredutível $X$ de dimensão $d$, o corpo de funções $k(X)$ é uma extensão de corpos finitamente gerada de $k$ com grau de transcendência $d$. Duas variedades irredutíveis são birracionais precisamente quando seus corpos de funções são isomorfos como $k$-corpos.

## Teorema e demonstração

**Teorema.** Seja $X$ uma variedade afim irredutível sobre $k$. Então $\dim X=\operatorname{trdeg}_k k(X)$. Se $X$ é uma curva afim, $k(X)$ é uma extensão finitamente gerada de $k$ com grau de transcendência um, e toda função racional não constante $f\in k(X)$ define um morfismo finito de um subconjunto aberto não vazio da curva para $\mathbb{A}^1_k$ cujo grau é igual a $[k(X):k(f)]$.

**Esboço da demonstração.** Escolha uma base de transcendência $t_1,\dots,t_d$ de $k(X)$ sobre $k$. A aplicação $k[t_1,\dots,t_d]\to k[X]$ estende-se a uma aplicação finita pelo teorema de normalização de Noether aplicado ao domínio finitamente gerado $k[X]$: existem elementos algebricamente independentes tais que $k[X]$ é integral sobre um subanel de polinômios. Extensões integrais preservam a dimensão de Krull porque satisfazem as propriedades de subida e descida, logo $\dim k[X]=d$. Como $\dim X=\dim k[X]$, a igualdade segue. Para uma curva, um elemento não nulo $f\in k(X)$ é transcendente sobre $k$ porque o grau de transcendência é um, então $k(f)$ é um corpo de funções racionais e $k(X)$ é finito sobre ele. Essa dedução conecta a dimensão à independência algébrica e faz a teoria das curvas reduzir-se a extensões finitas de $k(t)$.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** O plano afim $\mathbb{A}^2_k$ tem anel de coordenadas $k[x,y]$ e corpo de funções $k(x,y)$ com grau de transcendência 2, coincidindo com a dimensão 2. A parábola $X=V(y-x^2)$ tem anel de coordenadas $k[X]\cong k[x]$ via $y\mapsto x^2$. Portanto $k(X)\cong k(x)$ tem grau de transcendência 1, logo a parábola é uma curva. O corpo gerado por $x$ já determina $y$, então não há funções transcendentes adicionais sobre a parábola.

**Contraexemplo.** O corpo de funções racionais $k(x)$ é estritamente maior que o anel de coordenadas $k[x]$. O elemento $1/x$ é regular no conjunto aberto denso $x\neq0$, mas tem um polo em $x=0$ e não pertence a $k[x]$. Assim, uma função racional sobre uma variedade não precisa ser globalmente regular, e o corpo de funções é um invariante birracional, e não um substituto para o anel de coordenadas.

**Erro comum.** Um estudante pode concluir que duas variedades com corpos de funções isomorfos são isomorfas. A cúspide $C=V(y^2-x^3)$ tem corpo de funções $k(t)$ via $t=y/x$ e é birracional a $\mathbb{A}^1$, mas $C$ é singular na origem e seu anel de coordenadas $k[t^2,t^3]$ não é isomorfo a $k[t]$. A equivalência birracional permite isomorfismo apenas em um subconjunto aberto não vazio.

## Conceitos relacionados

Esta lição baseia-se em variedades irredutíveis, anéis de coordenadas e extensões de corpos. Ela conduz a aplicações racionais e equivalência birracional, teoria da dimensão e normalização de curvas.

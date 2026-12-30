# Aplicações racionais e equivalência birracional

As aplicações racionais são as aplicações da geometria algébrica que podem não estar definidas em um subconjunto fechado próprio. Elas são construídas a partir de razões de polinômios e frequentemente possuem lugares de indeterminação onde numerador e denominador se anulam simultaneamente. Uma aplicação racional com inversa racional é uma equivalência birracional, e duas variedades irredutíveis são birracionais exatamente quando compartilham um corpo de funções.

## Definições e hipóteses

Seja $X$ uma variedade irredutível sobre $k$ e seja $Y\subset\mathbb{P}^m_k$ projetiva. Uma aplicação racional $f:X\dashrightarrow Y$ é dada em um subconjunto aberto denso $U\subset X$ por polinômios homogêneos
$$f(P)=[f_0(P):\dots:f_m(P)]$$
que não se anulam todos em $U$, a menos de multiplicação por uma função racional não nula comum.

**Definição.** Duas aplicações racionais $f,g:X\dashrightarrow Y$ são iguais se coincidem em um subconjunto aberto não vazio de $X$. Uma aplicação racional é dominante quando sua imagem é densa em $Y$. Uma aplicação racional dominante $f:X\dashrightarrow Y$ é birracional se existe uma aplicação racional dominante $g:Y\dashrightarrow X$ com $g\circ f=\operatorname{id}_X$ e $f\circ g=\operatorname{id}_Y$ como aplicações racionais. O lugar de indeterminação de $f$ é o subconjunto fechado onde todos os representantes das coordenadas se anulam.

## Teorema e demonstração

**Teorema.** Para variedades irredutíveis $X$ e $Y$ sobre $k$, uma aplicação racional dominante $f:X\dashrightarrow Y$ induz um homomorfismo de corpos $k$-linear injetor $f^*:k(Y)\to k(X)$, e $f$ é birracional se e somente se $f^*$ é um isomorfismo. Consequentemente, duas variedades irredutíveis são birracionais precisamente quando possuem corpos de funções isomorfos sobre $k$.

**Esboço da demonstração.** Uma função racional $h\in k(Y)$ é representada localmente por um quociente de polinômios homogêneos em $Y$; puxar seus coeficientes ao longo de $f$ produz uma função racional $f^*h\in k(X)$, definida na pré-imagem do domínio de $f$ e $h$. Se $f^*h=0$ então $h$ se anula em um subconjunto aberto denso da imagem de $f$, logo em todo $Y$ por densidade, de modo que $h=0$. Assim $f^*$ é injetora. Se $f$ tem inversa racional $g$, então $(g\circ f)^* = f^*\circ g^*$ e $(f\circ g)^*=g^*\circ f^*$ são identidades, logo $f^*$ é um isomorfismo. Reciprocamente, um isomorfismo de corpos de funções permite expressar coordenadas geradoras de $X$ como funções racionais das coordenadas de $Y$ e vice-versa, definindo aplicações racionais inversas. Essa derivação estabelece a correspondência exata entre geometria birracional e corpos de funções.

Resolver a indeterminação de uma aplicação racional em uma superfície é realizado por uma sequência de explosões de pontos, cada passo substituindo um ponto indeterminado por um divisor excepcional projetivo.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Defina a aplicação racional $f:\mathbb{A}^2_k\dashrightarrow\mathbb{P}^1_k$ por $[x:y]$ e seja $C$ a cúspide $V(y^2-x^3)$. No subconjunto aberto $x\neq0$ de $C$ o parâmetro $t=y/x$ satisfaz $t^2=y^2/x^2=x$ e $t^3=t\cdot x=y$, logo $(x,y)=(t^2,t^3)$. A aplicação $g:\mathbb{A}^1_k\to C$, $t\mapsto(t^2,t^3)$ é birracional com inversa racional $(x,y)\mapsto y/x$ em $x\neq0$. Ambos os corpos de funções são $k(t)$, confirmando a equivalência birracional.

**Contraexemplo.** A aplicação racional $\mathbb{A}^2_k\dashrightarrow\mathbb{P}^1_k$, $(x,y)\mapsto[x:y]$, não está definida na origem porque ambas as coordenadas se anulam. Ela não pode ser estendida a um morfismo $\mathbb{A}^2_k\to\mathbb{P}^1_k$ definido apenas por polinômios, pois qualquer par de polinômios $(f,g)$ representando a mesma aplicação em um aberto denso teria que satisfazer $f y=g x$, forçando ambos a se anularem na origem após comparação de graus. Assim, uma aplicação racional é genuinamente apenas parcial, e uma modificação birracional como explodir a origem é necessária para torná-la regular.

**Erro comum.** Os estudantes frequentemente tratam uma equivalência birracional como um isomorfismo. A aplicação de normalização $\mathbb{A}^1_k\to C$, $t\mapsto(t^2,t^3)$, é birracional e bijetora nos pontos, mas não é um isomorfismo de variedades porque sua inversa $y/x$ não é regular na origem da cúspide. A equivalência birracional permite lugares excepcionais onde as duas variedades diferem.

## Conceitos relacionados

Esta aula se baseia em corpos de funções de variedades. Ela prepara explosões e divisores excepcionais, resolução de singularidades e normalização de curvas.

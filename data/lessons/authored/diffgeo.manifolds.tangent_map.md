# Aplicações tangentes e diferenciais

A diferencial de uma aplicação suave é a aplicação linear sobre vetores tangentes induzida pela derivação de curvas que passam por um ponto. Em coordenadas, ela é representada pela matriz jacobiana.

## Definição

Para uma aplicação suave $f:M^m\to N^n$ e $p\in M$, a diferencial $df_p:T_pM\to T_{f(p)}N$ leva a classe de velocidade $[\gamma]$ de uma curva suave com $\gamma(0)=p$ em $[f\circ\gamma]$. Em coordenadas locais $x$ e $y$, as entradas da matriz são $(df_p)^i{}_j=\partial\hat f^i/\partial x^j$ em $x(p)$. Esta é uma matriz $n\times m$. A diferencial é linear e se anula sobre o vetor tangente nulo.

## Teorema e demonstração

**Teorema.** Se $f$ e $g$ são suaves, então $d(g\circ f)_p=dg_{f(p)}\circ df_p$. Um difeomorfismo tem diferencial invertível em todo ponto, com inversa $d(f^{-1})_{f(p)}$. A aplicação $f$ é uma imersão em $p$ exatamente quando $df_p$ é injetora e uma submersão em $p$ exatamente quando $df_p$ é sobrejetora.

**Esboço da demonstração.** Para uma curva $\gamma$ com $\gamma(0)=p$ e $\gamma'(0)=v$, derive $g\circ f\circ\gamma$ em 0 pela regra da cadeia para obter $dg_{f(p)}(df_p(v))$. A derivação em coordenadas fornece a fórmula jacobiana. Aplicando a regra da cadeia a $f^{-1}\circ f=\mathrm{id}$ prova-se a afirmação sobre a inversa.

## Exemplo resolvido

Seja $f:\mathbb R^2\to\mathbb R^3$ dada por $f(x,y)=(x,y,x^2+y^2)$. A jacobiana em $(x,y)$ é
$$df_{(x,y)}=\begin{pmatrix}1&0\\0&1\\2x&2y\end{pmatrix}.$$
Em $(1,2)$, aplicando $df$ a $v=(3,-1)$, obtém-se
$$df_{(1,2)}(3,-1)=(3,-1,2\cdot3+4\cdot(-1))=(3,-1,2).$$
As duas primeiras linhas mostram posto 2 em todos os pontos, logo $f$ é uma imersão.

## Contraexemplo

Para $f(x)=x^2$ em $p=0$, a diferencial é a multiplicação por $f'(0)=0$, portanto não é injetora. A aplicação é suave, mas não é uma imersão em 0.

## Erros comuns

Não confunda a diferencial de uma aplicação $f:M\to N$ com a derivada exterior $df:T_pM\to\mathbb R$ de uma função escalar, que é um covetor. Em coordenadas, esses objetos têm formatos diferentes e transpor um no outro sem uma métrica é inválido.

## Conceitos relacionados

Baseia-se em aplicações suaves e difeomorfismos, além de derivadas paramétricas. Conduz a imersões e submersões, ao fibrado cotangente e às derivadas de Lie.

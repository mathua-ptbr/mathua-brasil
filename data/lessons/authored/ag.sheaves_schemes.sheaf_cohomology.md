# Cohomologia de feixes

A cohomologia de feixes mede a falha do levantamento local de seções globais e fornece os funtores derivados corretos do funtor de seções globais. Em esquemas afins, a cohomologia superior de feixes quase coerentes se anula, enquanto no espaço projetivo os fibrados de retas têm dimensões de cohomologia explicitamente computáveis governadas pelo grau. Para curvas, a cohomologia de feixes reproduz Riemann-Roch e a dualidade de Serre em linguagem geométrica.

## Definições e hipóteses

Seja $X$ um espaço topológico e seja $\mathcal{F}$ um feixe de grupos abelianos sobre $X$. Escolha uma resolução injetiva
$$0\to\mathcal{F}\to\mathcal{I}^0\to\mathcal{I}^1\to\mathcal{I}^2\to\dots$$
na categoria dos feixes de grupos abelianos, e defina
$$H^i(X,\mathcal{F})=\ker(d^i:\Gamma(X,\mathcal{I}^i)\to\Gamma(X,\mathcal{I}^{i+1}))/\operatorname{im}(d^{i-1})$$
para $i\ge0$, com $H^0(X,\mathcal{F})=\Gamma(X,\mathcal{F})$.

**Definição.** Um feixe $\mathcal{F}$ é acíclico para $\Gamma$ quando $H^i(X,\mathcal{F})=0$ para todo $i>0$; feixes flácidos e feixes quase coerentes sobre esquemas afins são acíclicos. Para uma sequência exata curta de feixes de grupos abelianos
$$0\to\mathcal{F}'\to\mathcal{F}\to\mathcal{F}''\to0,$$
existe uma sequência exata longa em cohomologia:
$$0\to H^0(X,\mathcal{F}')\to H^0(X,\mathcal{F})\to H^0(X,\mathcal{F}'')\to H^1(X,\mathcal{F}')\to H^1(X,\mathcal{F})\to\dots$$
Sobre uma curva projetiva lisa, $H^1(C,\mathcal{O}_C(D))=H^0(C,\Omega^1_C\otimes\mathcal{O}_C(-D))^\vee$ pela dualidade de Serre.

## Teorema e demonstração

**Teorema.** Seja $k$ um corpo.
1. Para um esquema afim $X=\operatorname{Spec}A$ e um feixe quase coerente $\widetilde M$, $H^i(X,\widetilde M)=0$ para todo $i>0$.
2. Para um esquema projetivo $X$ sobre $k$ e um feixe coerente $\mathcal{F}$, cada $H^i(X,\mathcal{F})$ é um $k$-espaço vetorial de dimensão finita.
3. Sobre $\mathbb{P}^1_k$, para um fibrado de retas $\mathcal{O}(n)$:
$$h^0(\mathbb{P}^1,\mathcal{O}(n))=\begin{cases} n+1 & n\ge0,\\ 0 & n<0,\end{cases}$$
$$h^1(\mathbb{P}^1,\mathcal{O}(n))=\begin{cases} 0 & n\ge-1,\\ -n-1 & n\le-2,\end{cases}$$
e a característica de Euler é $\chi(\mathcal{O}(n))=h^0-h^1=n+1$.
4. Para uma soma direta $\mathcal{O}(a)\oplus\mathcal{O}(b)$, a cohomologia se decompõe aditivamente e $h^0=a+b+2$ quando $a,b\ge0$.

**Esboço da demonstração.** O teorema de Serre sobre afins mostra que um feixe quase coerente sobre um esquema afim admite uma resolução por somas diretas de feixes associados a módulos livres, e o funtor de seções sobre tais feixes livres é exato no sentido relevante, implicando o anulamento da cohomologia superior. Sobre $\mathbb{P}^1$, cubra pelas duas cartas afins padrão $U_0,U_1$; sua interseção é o aberto principal $D(t)\cong\mathbb{A}^1\setminus\{0\}$. O complexo de Čech é
$$0\to L(n)_{U_0}\oplus L(n)_{U_1}\to L(n)_{U_0\cap U_1}\to0,$$
cujo núcleo e conúcleo calculam $H^0$ e $H^1$. Os espaços de seções são pedaços de polinômios de Laurent homogêneos de grau $n$ nas variáveis $x_0,x_1$; suas dimensões fornecem $h^0=n+1$ para $n\ge0$ e $h^1=-n-1$ para $n\le-2$. A dualidade de Serre identifica $H^1(\mathcal{O}(n))$ com o dual de $H^0(\mathcal{O}(-n-2))$, o que fornece o mesmo intervalo negativo. Essa derivação reduz a cohomologia de feixes sobre a reta projetiva a um cálculo de álgebra linear com dois termos.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Sobre $\mathbb{P}^1_k$, considere $\mathcal{O}(3)$. O espaço de seções de polinômios homogêneos de grau três em duas variáveis tem base $x_0^3,x_0^2x_1,x_0x_1^2,x_1^3$, logo $h^0(\mathcal{O}(3))=4$. A primeira cohomologia se anula porque $3\ge-1$, então $h^1(\mathcal{O}(3))=0$ e $\chi(\mathcal{O}(3))=4-0=4$, coincidindo com $n+1=3+1$. Para a torção negativa $\mathcal{O}(-2)$, temos $h^0=0$ e $h^1=2-1=1$, logo $\chi(\mathcal{O}(-2))=0-1=-1$, coincidindo novamente com $n+1=-1$.

**Contraexemplo.** Um feixe coerente não nulo não precisa ter seções globais. O fibrado de retas $\mathcal{O}_{\mathbb{P}^1}(-1)$ tem grau $-1$, e toda seção global seria um polinômio homogêneo de grau $-1$, dos quais não há nenhum. Assim, $H^0(\mathbb{P}^1,\mathcal{O}(-1))=0$, ainda que o fibrado de retas seja localmente livre de posto um e não nulo em todo ponto. Sua primeira cohomologia também se anula porque $-1\ge-1$, logo é acíclico apesar de ser não trivial.

**Erro comum.** Um estudante pode supor que a cohomologia de feixes se anula sobre todo aberto afim ou para todo feixe. O teorema de anulamento de Serre diz que a cohomologia superior se anula sobre esquemas afins para feixes quase coerentes; feixes arbitrários de grupos abelianos ainda podem ter cohomologia não nula sobre um espaço afim com a topologia de Zariski. Sobre a reta projetiva, deve-se também respeitar o corte de grau: $h^0(\mathcal{O}(n))=n+1$ apenas para $n\ge0$, enquanto para $n\le-2$ a primeira cohomologia é o grupo não nulo de dimensão $-n-1$.

## Conceitos relacionados

Esta lição se baseia em feixes, cohomologia de grupos abelianos e fibrados de retas. Ela unifica Riemann-Roch, a dualidade de Serre e o cálculo de espaços de seções sobre variedades projetivas.

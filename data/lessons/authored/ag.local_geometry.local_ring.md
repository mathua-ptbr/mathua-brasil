# Anéis locais de variedades

O anel local de uma variedade em um ponto registra as funções regulares definidas em alguma vizinhança desse ponto. Ele é obtido localizando o anel de coordenadas no ideal maximal do ponto e é um anel local com um único ideal maximal. Sua dimensão de Krull é igual à dimensão da variedade naquele ponto e, para curvas suaves, é um anel de valoração discreta com um uniformizante.

## Definições e hipóteses

Seja $X$ uma variedade afim sobre um corpo $k$ e seja $P\in X$ um ponto fechado com ideal maximal $\mathfrak{m}_P\subset k[X]$. O anel local de $X$ em $P$ é a localização
$$\mathcal{O}_{X,P}=\left\{\frac{f}{g}:f,g\in k[X],\ g(P)\neq0\right\}=(k[X])_{\mathfrak{m}_P}.$$
Seu ideal maximal é $\mathfrak{m}_{X,P}=\mathfrak{m}_P\mathcal{O}_{X,P}$ e seu corpo residual é $\mathcal{O}_{X,P}/\mathfrak{m}_{X,P}\cong k$.

**Definição.** Um anel local $(R,\mathfrak{m})$ é regular quando $\dim_k \mathfrak{m}/\mathfrak{m}^2=\dim R$. Para uma curva suave, o anel local em um ponto fechado é um anel de valoração discreta: um anel local regular de dimensão um. Seu único ideal maximal é gerado por um uniformizante $t$, e todo elemento não nulo $f\in\mathcal{O}_{X,P}$ pode ser escrito $f=u t^m$ com $u$ uma unidade e $m\ge0$ a ordem de anulamento $v_P(f)$.

## Teorema e demonstração

**Teorema.** Seja $X$ uma variedade irredutível de dimensão $d$ sobre um corpo algebricamente fechado e seja $P\in X$ um ponto fechado. Então:
1. $\mathcal{O}_{X,P}$ é um domínio local noetheriano de dimensão de Krull $d$.
2. A dimensão de imersão $\dim_k \mathfrak{m}_{X,P}/\mathfrak{m}_{X,P}^2$ é igual a $\dim_k T_PX$ e é pelo menos $d$.
3. $P$ é suave se e somente se $\mathcal{O}_{X,P}$ é regular, ou seja, $\dim_k\mathfrak{m}_{X,P}/\mathfrak{m}_{X,P}^2=d$.
4. Se $d=1$ e $P$ é suave, $\mathcal{O}_{X,P}$ é um anel de valoração discreta e $v_P(fg)=v_P(f)+v_P(g)$ para $f,g$ não nulos.

**Esboço da demonstração.** A localização preserva a dimensão de Krull ao longo de ideais primos cujo fecho contém $P$, e todas as cadeias de primos em $k[X]$ podem ser encaminhadas por ideais maximais, dando $\dim\mathcal{O}_{X,P}=\dim k[X]=d$ para um ponto em uma variedade de dimensão pura. O quociente $\mathfrak{m}/(\mathfrak{m}^2+\mathfrak{m})$ identifica o espaço tangente dual com derivações calculadas em $P$, dando a fórmula da dimensão de imersão. Um anel local noetheriano de dimensão um com espaço cotangente unidimensional tem ideal maximal principal $(t)$ e satisfaz o axioma de valoração porque a divisibilidade por potências de $t$ é determinada pela pertinência a $(t^m)$. Essa derivação conecta a álgebra local às ordens de anulamento em curvas.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Na reta afim $\mathbb{A}^1_k$ em $P=0$, o anel local é $\mathcal{O}_{\mathbb{A}^1,0}=k[x]_{(x)}$. Os elementos são frações $f/g$ com $g(0)\neq0$, como $1/(1-x)=1+x+x^2+\dots$ como série formal e $x/(x-1)$, enquanto $1/x\notin\mathcal{O}_{\mathbb{A}^1,0}$. O ideal maximal é $(x)$ e $x$ é um uniformizante. A função $x^2(x-1)$ tem ordem de anulamento 2 em 0 porque $x-1$ é uma unidade no anel local.

**Contraexemplo.** O anel local em um ponto singular não precisa ser regular. Na cúspide $C=V(y^2-x^3)$ na origem, o anel local $\mathcal{O}_{C,0}$ tem dimensão de Krull um, mas o ideal maximal é gerado pelas imagens de $x$ e $y$. O quociente $\mathfrak{m}/\mathfrak{m}^2$ tem base $x,y$ e dimensão dois, logo o anel local não é regular. Assim, dimensão um não implica que todo anel local seja um anel de valoração discreta.

**Erro comum.** Um estudante pode confundir o anel de polinômios $k[x]$ com o anel local $k[x]_{(x)}$ ou com sua completação $k[[x]]$. O anel local contém funções racionais regulares perto de 0, como $1/(1-x)$, mas não séries de potências com infinitos termos como elementos algébricos. A completação $k[[x]]$ é maior que o anel local e mantém a mesma dimensão, mas perde a distinção entre morfismos algébricos e formais.

## Conceitos relacionados

Esta aula se apoia em anéis de coordenadas e espaços tangentes de Zariski. Ela dá suporte à multiplicidade de interseção, valorações em curvas, regularidade e normalização de pontos singulares.

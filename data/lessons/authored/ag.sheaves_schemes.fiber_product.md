# Produtos fibrados de esquemas

Produtos fibrados colam dois esquemas sobre uma base comum e codificam interseções, fibras e mudança de base em uma única construção. Para esquemas afins, eles correspondem a produtos tensoriais de anéis, de modo que a geometria sobre uma base se torna álgebra sobre o anel base. As fibras de morfismos são produtos fibrados especiais, e podem ser vazias ou não reduzidas mesmo quando a fonte e o alvo são lisos.

## Definições e hipóteses

Sejam $f:X\to S$ e $g:Y\to S$ morfismos de esquemas. Seu produto fibrado é um esquema $X\times_S Y$ equipado com projeções $p:X\times_S Y\to X$ e $q:X\times_S Y\to Y$ satisfazendo $f\circ p=g\circ q$ e a propriedade universal: para todo esquema $T$ existe uma bijeção
$$\operatorname{Hom}_S(T,X\times_S Y)\cong\operatorname{Hom}_S(T,X)\times\operatorname{Hom}_S(T,Y).$$
Para esquemas afins $\operatorname{Spec}A\to\operatorname{Spec}R$ e $\operatorname{Spec}B\to\operatorname{Spec}R$, o produto fibrado é
$$\operatorname{Spec}A\times_{\operatorname{Spec}R}\operatorname{Spec}B\cong\operatorname{Spec}(A\otimes_R B).$$

**Definição.** A fibra de um morfismo $f:X\to S$ sobre um ponto $s\in S$ é a mudança de base $X_s=X\times_S\operatorname{Spec}\kappa(s)$, onde $\kappa(s)=\mathcal{O}_{S,s}/\mathfrak{m}_s$ é o corpo residual. O morfismo diagonal $\Delta_{X/S}:X\to X\times_S X$ é o único morfismo cujas duas projeções são a identidade, e $X$ é separado sobre $S$ quando $\Delta$ é uma imersão fechada.

## Teorema e demonstração

**Teorema.** Sejam $X,Y,S$ esquemas com morfismos $X\to S$ e $Y\to S$. Então o produto fibrado $X\times_S Y$ existe e é único a menos de isomorfismo único. Seu funtor de pontos é o produto fibrado de funtores. Se $X=\operatorname{Spec}A$ e $Y=\operatorname{Spec}B$ são afins sobre $S=\operatorname{Spec}R$, então $X\times_S Y=\operatorname{Spec}(A\otimes_R B)$. Para uma extensão de corpos $K/k$ e um $k$-esquema $X$, a mudança de base é $X_K=X\times_{\operatorname{Spec}k}\operatorname{Spec}K$, e os pontos racionais de X sobre K correspondem a morfismos $\operatorname{Spec}K\to X$.

**Esboço da demonstração.** O produto tensorial $A\otimes_R B$ tem a propriedade universal de um coproduto na categoria das $R$-álgebras comutativas: um morfismo de $R$-álgebras $A\otimes_R B\to C$ é o mesmo que um par de morfismos de $R$-álgebras $A\to C$ e $B\to C$ que coincidem sobre $R$. Aplicando a anti-equivalência entre esquemas afins e anéis, isso se transforma na propriedade universal do produto fibrado. Para esquemas gerais, cubra $S$ por abertos afins $W_i$, cubra as pré-imagens por abertos afins $U_{ij}$ e $V_{ik}$ e cole os produtos fibrados afins $\operatorname{Spec}(A_{ij}\otimes_{\mathcal{O}_S(W_i)}B_{ik})$ ao longo das interseções; a compatibilidade segue da unicidade dos produtos tensoriais e da colagem de morfismos por feixes. Essa derivação mostra que a existência de produtos fibrados se reduz a produtos tensoriais afins e colagem. Para a fibra sobre um ponto $s$, o produto tensorial usa o corpo residual $\kappa(s)$, que pode ser extraído do talo em $s$.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Seja $k=\mathbb{F}_q$. A reta afim sobre $k$ é $\mathbb{A}^1_k=\operatorname{Spec}k[x]$ e o plano afim é $\operatorname{Spec}k[x,y]$. Seu produto fibrado sobre $\operatorname{Spec}k$ é
$$\operatorname{Spec}k[x]\times_{\operatorname{Spec}k}\operatorname{Spec}k[y]\cong\operatorname{Spec}(k[x]\otimes_k k[y])\cong\operatorname{Spec}k[x,y]=\mathbb{A}^2_k.$$
Os pontos racionais satisfazem $q$ escolhas para a primeira coordenada vezes $q$ escolhas para a segunda, dando $q^2$ pontos, o que coincide com o produto das contagens de pontos $q\cdot q$.

**Contraexemplo.** O produto fibrado sobre uma base pode ser vazio mesmo quando ambos os fatores têm pontos. Tome $\operatorname{Spec}\mathbb{Q}\to\operatorname{Spec}\mathbb{Z}$ e $\operatorname{Spec}\mathbb{F}_p\to\operatorname{Spec}\mathbb{Z}$. Então
$$\operatorname{Spec}\mathbb{Q}\times_{\operatorname{Spec}\mathbb{Z}}\operatorname{Spec}\mathbb{F}_p\cong\operatorname{Spec}(\mathbb{Q}\otimes_{\mathbb{Z}}\mathbb{F}_p)=\operatorname{Spec}0=\emptyset,$$
porque em $\mathbb{Q}\otimes_{\mathbb{Z}}\mathbb{F}_p$ tem-se $1\otimes1=(p\cdot(1/p))\otimes1=(1/p)\otimes(p\cdot1)=(1/p)\otimes0=0$. Assim, nenhum primo de $\mathbb{Z}$ está simultaneamente sobre característica zero e característica $p$.

**Erro comum.** Os estudantes frequentemente supõem que a fibra sobre um ponto é apenas a pré-imagem conjuntista ou que é sempre reduzida. O morfismo $\mathbb{A}^1_k\to\mathbb{A}^1_k$ dado por $x\mapsto x^2$ tem fibra sobre 0 igual a $\operatorname{Spec}k[x]/(x^2)$, um ponto duplo não reduzido, mesmo que a fonte seja lisa. As fibras esquemáticas exigem produtos tensoriais com corpos residuais e preservam informação nilpotente que as pré-imagens conjuntistas usuais descartam.

## Conceitos relacionados

Esta aula se baseia em espectros, esquemas e pullbacks categóricos. Ela sustenta mudança de base, separabilidade, fibras de morfismos, feixes coerentes sob mudança de base e cohomologia de feixes.

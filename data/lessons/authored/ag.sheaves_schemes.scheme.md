# Esquemas e esquemas afins

Um esquema é um espaço localmente anelado coberto por subconjuntos abertos, cada um isomorfo ao espectro de um anel comutativo. Essa definição generaliza as variedades algébricas ao permitir anéis de base arbitrários, funções nilpotentes e pontos genéricos. Os esquemas afins formam uma categoria contravariante equivalente à categoria dos anéis comutativos, enquanto os esquemas gerais são colados a partir de cartas afins, assim como as variedades diferenciáveis são coladas a partir de cartas coordenadas.

## Definições e hipóteses

Um esquema afim é um espaço localmente anelado isomorfo a $\operatorname{Spec}R$ para algum anel comutativo $R$. Um esquema é um espaço localmente anelado $(X,\mathcal{O}_X)$ tal que todo ponto $x\in X$ possui uma vizinhança aberta $U\subset X$ para a qual $(U,\mathcal{O}_X|_U)$ é um esquema afim.

**Definição.** Um morfismo de esquemas é um morfismo de espaços localmente anelados. A categoria dos esquemas possui produtos fibrados. Para um corpo $k$, um esquema sobre $k$ é um esquema $X$ com um morfismo $X\to\operatorname{Spec}k$; um $k$-esquema afim tem a forma $\operatorname{Spec}A$ para uma $k$-álgebra $A$. Um esquema é reduzido se todos os seus anéis locais não possuem nilpotentes não nulos, e é de tipo finito sobre $k$ se é coberto por um número finito de abertos afins $\operatorname{Spec}A_i$, com cada $A_i$ uma $k$-álgebra finitamente gerada. Uma variedade algébrica sobre $k$ é um esquema reduzido, separado e de tipo finito sobre $k$.

## Teorema e demonstração

**Teorema.** Seja $k$ um corpo.
1. O funtor $R\mapsto\operatorname{Spec}R$ é uma anti-equivalência entre a categoria dos anéis comutativos e a categoria dos esquemas afins, com inverso $\Gamma(X,\mathcal{O}_X)$.
2. Todo esquema é um colimite de seus subesquemas afins abertos, e a colagem de esquemas afins compatíveis ao longo de subesquemas abertos produz um esquema.
3. $\mathbb{A}^n_k=\operatorname{Spec}k[x_1,\dots,x_n]$ e seus pontos fechados sobre um corpo algebricamente fechado correspondem a $k^n$.
4. A reta projetiva $\mathbb{P}^1_k$ é um esquema obtido colando duas cópias de $\mathbb{A}^1_k$ ao longo de $D(t)\cong\mathbb{A}^1_k\setminus\{0\}$ por meio de $s=1/t$, e não é afim.

**Esboço da demonstração.** A equivalência para esquemas afins decorre do teorema dos espaços anelados para espectros: as seções globais recuperam $R$ e os morfismos correspondem a homomorfismos de anéis, pois as localizações nos talos são locais. Para um esquema geral, cada ponto está contido em um aberto afim, e os axiomas de feixe colam as estruturas de espaço localmente anelado; a compatibilidade nas interseções é a condição de cociclo para a colagem. O espaço afim de dimensão $n$ é o espectro do anel de polinômios, e os pontos fechados sobre um corpo algebricamente fechado são os ideais maximais $(x_1-a_1,\dots,x_n-a_n)$. A reta projetiva é coberta pelas duas cartas afins padrão $U_0,U_1\cong\mathbb{A}^1_k$, com anel de coordenadas da interseção $k[t,t^{-1}]$, coladas pelo isomorfismo $t\mapsto t^{-1}$. Ela não pode ser afim porque $\Gamma(\mathbb{P}^1,\mathcal{O})=k$; se fosse isomorfa a $\operatorname{Spec}R$, então $R\cong k$ e $\operatorname{Spec}R$ seria um único ponto, enquanto $\mathbb{P}^1$ possui infinitos pontos fechados sobre um corpo infinito. Essa dedução mostra como as cartas afins locais se reúnem em esquemas projetivos.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** O esquema afim $\mathbb{A}^2_{\mathbb{F}_q}=\operatorname{Spec}\mathbb{F}_q[x,y]$ tem pontos fechados correspondentes aos ideais maximais $(x-a,y-b)$ com $a,b\in\mathbb{F}_q$, logo possui $q^2$ pontos racionais. A reta projetiva $\mathbb{P}^1_{\mathbb{F}_q}$ é colada a partir das duas cartas afins $U_0\cong\operatorname{Spec}\mathbb{F}_q[t]$ e $U_1\cong\operatorname{Spec}\mathbb{F}_q[s]$ ao longo de $t s=1$. Cada carta possui $q$ pontos fechados, a interseção possui $q-1$ pontos racionais $t\in\mathbb{F}_q^\times$ e a união possui $q+q-(q-1)=q+1$ pontos racionais, o que coincide com a fórmula dos pontos projetivos.

**Contraexemplo.** Nem todo esquema é afim. A reta projetiva $\mathbb{P}^1_k$ é um esquema coberto por duas retas afins, mas não é isomorfa ao espectro de nenhum anel. Suas seções globais são $\Gamma(\mathbb{P}^1_k,\mathcal{O})=k$, de modo que, se $\mathbb{P}^1_k\cong\operatorname{Spec}R$, então $R\cong k$ e $\operatorname{Spec}R$ seria um único ponto, contradizendo os infinitos pontos fechados de $\mathbb{P}^1_k$ sobre um corpo infinito.

**Erro comum.** Os estudantes frequentemente identificam uma variedade com seu conjunto de pontos fechados e esquecem os pontos genéricos ou a estrutura de esquema. O esquema afim $\operatorname{Spec}k[x]$ possui um ponto genérico $(0)$ além de seus pontos fechados $(x-a)$, e um esquema pode ser não reduzido, como em $\operatorname{Spec}k[\varepsilon]/(\varepsilon^2)$, ainda que seu conjunto subjacente de pontos seja um único ponto. Trabalhar apenas com pontos fechados perde informações sobre tangentes e deformações carregadas pelo feixe de estrutura.

## Conceitos relacionados

Esta lição se apoia em espaços anelados, espectros de anéis e colagens. Ela dá suporte a produtos fibrados de esquemas, feixes coerentes e cohomologia de feixes, bem como à linguagem esquemática para variedades.
